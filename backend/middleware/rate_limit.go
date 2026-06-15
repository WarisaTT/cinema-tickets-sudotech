package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// tokenBucket โครงสร้างกล่องเก็บโทเค็นของแต่ละเครื่องลูกค้า (IP Address)
type tokenBucket struct {
	tokens     float64   // จำนวนโทเค็นคงเหลือในปัจจุบันที่ใช้ยิง API ได้
	lastRefill time.Time // บันทึกเวลาที่เติมโทเค็นครั้งสุดท้าย
}

// IPCleanerRateLimiter ตัวควบคุมหลักระบบป้องกันการกระหน่ำกดจองและพ่นยิงสแปม
type IPCleanerRateLimiter struct {
	mu       sync.Mutex              // ตัวล็อกทรัพยากรสำหรับการทำ Thread Safety หลีกเลี่ยง Race Condition ใน map
	buckets  map[string]*tokenBucket // ข้อมูลถังเก็บบายพาสตามไอพีต้นทาง
	rate     float64                 // อัตราการเติมตั๋วสิทธิ์ต่อวินาที (เช่น 1 วินาที ได้สิทธิ์ยิงเพิ่ม 1 ครั้ง)
	capacity float64                 // ขนาดความจุตั๋วที่ถังเก็บได้สูงสุด (เพื่ออนุญาตการกระตุกโหลดหน้าแรกในจังหวะสั้นๆ)
}

// GlobalLimiter อินสแตนซ์สิทธิ์การควบคุมระดับไอพีโกลบอล
var GlobalLimiter *IPCleanerRateLimiter

// init ริเริ่มสร้างตัวจำกัดขอบเขตการยิงสิทธิ์ยิง API
func init() {
	GlobalLimiter = &IPCleanerRateLimiter{
		buckets:  make(map[string]*tokenBucket),
		rate:     1.0,  // เติม 1 โทเค็นต่อวินาที
		capacity: 30.0, // เก็บสะสมได้สูงสุด 30 โทเค็น
	}
}

// LimitIP ทำการตรวจสอบสิทธิ์และลดโทเค็นในถังของเครื่องผู้ใช้งานตามไอพี
func (lim *IPCleanerRateLimiter) Allow(ip string) bool {
	lim.mu.Lock()
	defer lim.mu.Unlock()

	now := time.Now()
	bucket, exists := lim.buckets[ip]

	// หากพบว่าไอพีนี้เพิ่งเข้ามายิงครั้งแรก ให้สร้างถังใหม่พร้อมสิทธิ์เต็มพิกัด
	if !exists {
		lim.buckets[ip] = &tokenBucket{
			tokens:     lim.capacity,
			lastRefill: now,
		}
		return true
	}

	// 1. เติมโทเค็นตามระยะเวลาที่ห่างหายไปจากการเข้าใช้ล่าสุด (Refill Rate)
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens += elapsed * lim.rate
	bucket.lastRefill = now

	// จำกัดขอบเขตไม่ให้จำนวนโทเค็นในถังเก็บเกินขนาดความจุสูงสุด
	if bucket.tokens > lim.capacity {
		bucket.tokens = lim.capacity
	}

	// 2. ตรวจสอบว่ามีสิทธิ์เหลือพอยิง API หรือไม่ (ต้องมีอย่างน้อย 1 โทเค็น)
	if bucket.tokens >= 1.0 {
		bucket.tokens -= 1.0 // ลดทอนโทเค็นสำหรับการขอใช้ API ในรอบปัจจุบัน
		return true
	}

	// หากโทเค็นต่ำกว่า 1 แปลว่าเข้าถี่เกินกำหนด ไม่อนุญาตให้เชื่อมต่อในจังหวะนี้
	return false
}

// RateLimitMiddleware Middleware ดักควบคุมสปีดการยิงสิทธิ์ในเส้นทาง API เพื่อปกป้องเซิร์ฟเวอร์
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ค้นหาเลขไอพีจากเครื่องผู้ร้องขอเชื่อมต่อ
		ip := c.ClientIP()

		// ส่งไอพีไปประเมิน หากโทเค็นหมด ให้สกัดหยุดส่งคำสั่ง (429 Too Many Requests)
		if !GlobalLimiter.Allow(ip) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "คุณร้องขอข้อมูลเข้าบ่อยเกินกำหนด โปรดเว้นระยะเวลาสักครู่ก่อนทำรายการใหม่อีกครั้ง",
			})
			c.Abort() // ยุติการไหลข้อมูล
			return
		}

		c.Next() // อนุญาตให้ยิงข้อมูลสิทธิ์ผ่านเข้าสู่เซิร์ฟเวอร์
	}
}
