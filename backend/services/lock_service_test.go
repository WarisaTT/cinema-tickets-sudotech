package services

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cinemaTicket/backend/config"

	"github.com/go-redis/redis/v8"
)

// TestConcurrentLocking ทดสอบระบบความปลอดภัย Concurrency ของ Distributed Lock
// โดยจะทำการจำลองผู้ใช้ 20 คนกดคลิกแย่งจองตั๋วที่นั่งเก้าอี้ตัวเดียวกัน (E6) ในเวลาเสี้ยววินาทีเดียวกันพร้อมๆ กัน
// ระบบ Redis Distributed Lock จะต้องอนุญาตให้มีผู้ใช้เพียง 1 คนเท่านั้นที่จองสำเร็จ และอีก 19 คนต้องล้มเหลว
func TestConcurrentLocking(t *testing.T) {
	// 1. เชื่อมต่อระบบทดสอบกับ Redis Client บนเครื่องโฮสต์ (หรือ fallback เป็น localhost พอร์ต 6379)
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	config.RedisClient = rdb

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ทดสอบปิงเพื่อเช็กว่า Redis กำลังทำงานอยู่จริง
	_, err := config.RedisClient.Ping(ctx).Result()
	if err != nil {
		t.Skip("ระบบข้ามขั้นตอนการเทส เนื่องจากตรวจพบว่าไม่มีบริการ Redis เปิดทำงานอยู่บนเครื่องโฮสต์ (จะทำการเทสผ่านคอนเทนเนอร์หลักใน Docker)")
		return
	}

	// สร้างตัวจัดการล็อกที่นั่ง
	lockService := NewLockService()
	showtimeID := "test_showtime_concurrency"
	seats := []string{"E6"}

	// ล้างประวัติคีย์ E6 ใน Redis ก่อนทำเทสเพื่อความถูกต้องบริสุทธิ์ของสภาพทดสอบ
	_ = rdb.Del(ctx, "lock:showtime:test_showtime_concurrency:seat:E6").Err()

	// 2. ตั้งค่าตัวคุมจำนวน Goroutines Concurrency
	numConcurrentUsers := 20
	var wg sync.WaitGroup
	var successCount int64 // ตัวนับนับจำนวนผู้ใช้ที่ขอล็อกสำเร็จ (Thread-Safe Atomic Counter)
	var failCount int64    // ตัวนับจำนวนผู้ใช้ที่ชิงล็อกไม่ทันและได้รับความล้มเหลว

	// Barrier ช่องทางล็อกสัญญาณ เพื่อให้ด้ายทำงานเริ่มยิงส่งพร้อมกันเป๊ะๆ (Simultaneous Start)
	startBarrier := make(chan struct{})

	// 3. วนลูปปล่อยด้ายทำงาน Goroutines จำลองผู้ใช้ 20 คนพร้อมกัน
	for i := 0; i < numConcurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()

			// รอรับสัญญาณกระตุ้นการยิงเพื่อความไวและชนกันจริงๆ
			<-startBarrier

			// พยายามเข้าขอสิทธิ์ล็อก E6 เป็นเวลา 10 วินาทีในบริบทจำลอง
			userIDStr := fmt.Sprintf("mock_user_%d", userID)
			success, err := lockService.AcquireSeatsLock(context.Background(), showtimeID, seats, userIDStr, 10*time.Second)
			if err != nil {
				t.Errorf("เกิดข้อผิดพลาดรุนแรงในการส่งขอสิทธิ์ล็อก: %v", err)
				return
			}

			if success {
				// เพิ่มจำนวนการขอสำเร็จ (ใช้ atomic.AddInt64 เพื่อความปลอดภัยของ Thread)
				atomic.AddInt64(&successCount, 1)
			} else {
				atomic.AddInt64(&failCount, 1)
			}
		}(i)
	}

	// 4. สั่งทำลายกำแพงกั้นสัญญาณเพื่อปล่อยผู้ใช้ทั้งหมดให้แย่งชิงพร้อมกัน!
	close(startBarrier)
	wg.Wait() // รอด้ายทำงานทั้งหมดรันสำเร็จเสร็จสิ้น

	// 5. ประเมินและประมวลผลลัพธ์
	t.Logf("สรุปผลการเทสการล็อก: ยื่นขอสิทธิ์สำเร็จ: %d คน, โดนสกัดตกสิทธิ์ชิงไม่ทัน: %d คน", successCount, failCount)

	// ตรวจสอบหลักเกณฑ์ความปลอดภัยหลัก: ต้องมีคนสำเร็จเพียง 1 คนถ้วนเท่านั้น
	if successCount != 1 {
		t.Errorf("ความล้มเหลวด้านระบบป้องกันจองซ้ำ: มีผู้ทำรายการจองสำเร็จ %d คน (ควรต้องมีเพียง 1 คนเท่านั้น)", successCount)
	}

	// ตรวจสอบว่าคนโดนปฏิเสธสิทธิ์ต้องเท่ากับ 19 คนที่เหลือ
	expectedFails := int64(numConcurrentUsers - 1)
	if failCount != expectedFails {
		t.Errorf("จำนวนผู้จองล้มเหลวไม่ถูกต้อง: ได้ %d คน (ควรต้องเป็น %d คน)", failCount, expectedFails)
	}

	// ทำการเคลียร์ล้างประวัติหลังทำเทสเสร็จสิ้นเรียบร้อยเพื่อสุขอนามัยของฐานข้อมูลทดสอบ
	_ = rdb.Del(ctx, "lock:showtime:test_showtime_concurrency:seat:E6").Err()
}
