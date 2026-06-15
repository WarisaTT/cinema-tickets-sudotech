package services

import (
	"context"
	"fmt"
	"time"

	"cinemaTicket/backend/config"

	"github.com/go-redis/redis/v8"
)

// สคริปต์ Lua สำหรับการล็อกเก้าอี้หลายที่นั่งพร้อมกันแบบอะตอมมิก (Atomic Multi-Seat Lock)
// - ตรวจสอบว่าคีย์ที่นั่งทั้งหมดที่จะทำการจอง ต้องไม่มีคีย์ใดถูกล็อกอยู่เลย (EXISTS)
// - หากผ่านหมด จะทำการ SET คีย์ระบุเจ้าของ (ARGV[1] = user_id) และตั้งเวลาหมดอายุ (ARGV[2] = duration_ms)
// - คืนค่า 1 เมื่อล็อกที่นั่งทั้งหมดสำเร็จ, คืนค่า 0 หากมีที่นั่งใดที่นั่งหนึ่งถูกผู้อื่นจองหรือล็อกไปก่อนแล้ว
var lockLuaScript = redis.NewScript(`
	for i, key in ipairs(KEYS) do
		if redis.call("EXISTS", key) == 1 then
			return 0
		end
	end
	for i, key in ipairs(KEYS) do
		redis.call("SET", key, ARGV[1], "PX", ARGV[2])
	end
	return 1
`)

// สคริปต์ Lua สำหรับการปลดล็อกที่นั่งอย่างปลอดภัย (Safe Multi-Seat Release Lock)
// - ตรวจสอบค่าภายในคีย์ล็อกก่อนทำลายว่าตรงกับ user_id (ARGV[1]) ของคนจองจริงหรือไม่
// - ป้องกันปัญหาการลบตัวล็อกที่หมดอายุแล้ว แต่มีคนอื่นทำการล็อกต่อไปเรียบร้อยแล้ว (Race Condition)
var releaseLuaScript = redis.NewScript(`
	for i, key in ipairs(KEYS) do
		if redis.call("GET", key) == ARGV[1] then
			redis.call("DEL", key)
		end
	end
	return 1
`)

// LockService บริการสำหรับจัดการ Distributed Lock ของที่นั่งโรงหนัง
type LockService struct{}

// NewLockService ตัวสร้างบริการ LockService
func NewLockService() *LockService {
	return &LockService{}
}

// buildSeatKey จัดการฟอร์แมตคีย์ล็อกของแต่ละที่นั่งใน Redis เพื่อความเป็นระเบียบ
func (s *LockService) buildSeatKey(showtimeID string, seat string) string {
	return fmt.Sprintf("lock:showtime:%s:seat:%s", showtimeID, seat)
}

// AcquireSeatsLock พยายามขอสิทธิ์ล็อกที่นั่งทั้งหมดที่ระบุในรอบฉาย
// คืนค่า true หากล็อกสำเร็จทุกเก้าอี้, คืนค่า false หากล้มเหลว (มีที่นั่งไม่ว่าง)
func (s *LockService) AcquireSeatsLock(ctx context.Context, showtimeID string, seats []string, userID string, duration time.Duration) (bool, error) {
	// หากไม่มีการระบุที่นั่ง ให้ถือว่าไม่ต้องขอสิทธิ์ล็อกและผ่านทันที
	if len(seats) == 0 {
		return true, nil
	}

	// แปลงลิสต์ที่นั่งให้เป็นอาเรย์ของ Redis Keys ทั้งหมด
	keys := make([]string, len(seats))
	for i, seat := range seats {
		keys[i] = s.buildSeatKey(showtimeID, seat)
	}

	// คำนวณเวลาหมดอายุเป็นหน่วยมิลลิวินาที
	durationMs := duration.Milliseconds()

	// เรียกใช้งาน Lua Script ผ่าน Redis Client เพื่อส่งคำสั่งไปทำงานที่ฝั่งเซิร์ฟเวอร์แบบรอบเดียวจบ (Atomic)
	result, err := lockLuaScript.Run(ctx, config.RedisClient, keys, userID, durationMs).Result()
	if err != nil {
		return false, fmt.Errorf("เกิดข้อผิดพลาดในการรันสคริปต์ล็อก Redis: %v", err)
	}

	// ตรวจสอบผลลัพธ์: คืนค่า 1 แปลว่าผ่านหมด, คืนค่า 0 แปลว่าไม่สำเร็จ
	status, ok := result.(int64)
	if !ok {
		return false, fmt.Errorf("ผลลัพธ์จากสคริปต์ล็อกไม่อยู่ในฟอร์แมต int64 ที่ถูกต้อง")
	}

	return status == 1, nil
}

// ReleaseSeatsLock ปลดล็อกที่นั่งทั้งหมดที่ระบุ (เฉพาะกรณีที่ที่นั่งนั้นถูกล็อกโดย userID คนเดียวกันเท่านั้น)
func (s *LockService) ReleaseSeatsLock(ctx context.Context, showtimeID string, seats []string, userID string) error {
	if len(seats) == 0 {
		return nil
	}

	keys := make([]string, len(seats))
	for i, seat := range seats {
		keys[i] = s.buildSeatKey(showtimeID, seat)
	}

	// สั่งปลดล็อกผ่านสคริปต์เพื่อตรวจสอบสิทธิ์ความปลอดภัย (ไม่ให้ลบล็อกของผู้อื่น)
	_, err := releaseLuaScript.Run(ctx, config.RedisClient, keys, userID).Result()
	if err != nil {
		return fmt.Errorf("เกิดข้อผิดพลาดในการรันสคริปต์ปลดล็อก Redis: %v", err)
	}

	return nil
}

// GetLockedSeats ดึงข้อมูลที่นั่งที่ถูกล็อกทั้งหมดสำหรับรอบฉายที่ระบุ
// คืนค่าเป็น map ของชื่อที่นั่ง -> user_id ที่ทำการล็อกอยู่
func (s *LockService) GetLockedSeats(ctx context.Context, showtimeID string) (map[string]string, error) {
	lockedSeats := make(map[string]string)

	// สร้างเก้าอี้ทั้งหมดในโรงหนัง (ตามผัง แถว A-J คอลัมน์ 1-12 รวม 120 เก้าอี้)
	rows := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
	var seats []string
	var keys []string

	for _, r := range rows {
		for c := 1; c <= 12; c++ {
			seatName := fmt.Sprintf("%s%d", r, c)
			seats = append(seats, seatName)
			keys = append(keys, s.buildSeatKey(showtimeID, seatName))
		}
	}

	// ดึงค่าทั้งหมดใน Redis ในคำสั่งเดียวด้วย MGET (Multi-GET) เพื่อความเร็วสูงสุด แทนการวนลูปยิงทีละคำสั่ง
	values, err := config.RedisClient.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("การส่ง MGet ดึงที่นั่งเกิดข้อผิดพลาด: %v", err)
	}

	// ประมวลผลผลลัพธ์ที่ได้จากการ MGet
	for i, val := range values {
		if val != nil {
			// หากค่าไม่ว่างเปล่า แปลว่าที่นั่งนี้ถูกล็อกอยู่ ให้ดึงข้อมูลมาเก็บไว้ใน Map
			if strVal, ok := val.(string); ok {
				lockedSeats[seats[i]] = strVal
			}
		}
	}

	return lockedSeats, nil
}
