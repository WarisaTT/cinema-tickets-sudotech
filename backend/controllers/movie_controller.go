package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/models"
	"cinemaTicket/backend/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MovieController ตัวควบคุมจัดการการดึงข้อมูลรายชื่อหนังและผังที่นั่งในรอบฉาย
type MovieController struct {
	lockService *services.LockService
}

// NewMovieController ฟังก์ชันเริ่มเดินระบบ MovieController พร้อมใส่บริการล็อกที่นั่งเข้าใช้งาน
func NewMovieController(lockService *services.LockService) *MovieController {
	return &MovieController{
		lockService: lockService,
	}
}

// GetMovies ดึงรายการภาพยนตร์ทั้งหมดที่ลงทะเบียนไว้ในฐานข้อมูล MongoDB
func (m *MovieController) GetMovies(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var movies []models.Movie
	// ค้นหารายชื่อภาพยนตร์ทั้งหมดในตาราง 'movies'
	cursor, err := config.DB.Collection("movies").Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการโหลดรายการภาพยนตร์"})
		return
	}
	defer cursor.Close(ctx)

	// แปลงข้อมูลผลลัพธ์ทั้งหมดเข้าสู่อาเรย์สไลซ์ของ Go
	if err = cursor.All(ctx, &movies); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการแกะข้อมูลรายชื่อหนัง"})
		return
	}

	c.JSON(http.StatusOK, movies)
}

// GetMovieShowtimes ดึงตารางรอบฉายทั้งหมดของภาพยนตร์ที่เลือกตาม ID
func (m *MovieController) GetMovieShowtimes(c *gin.Context) {
	movieIDStr := c.Param("movie_id")
	// แปลงรหัสไอดีตัวอักษรให้กลายเป็น primitive.ObjectID ของ MongoDB
	movieID, err := primitive.ObjectIDFromHex(movieIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "รูปแบบรหัสภาพยนตร์ไม่ถูกต้อง"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var showtimes []models.Showtime
	// ค้นหารอบฉายทั้งหมดในตาราง 'showtimes' ที่สัมพันธ์กับภาพยนตร์เรื่องนี้
	cursor, err := config.DB.Collection("showtimes").Find(ctx, bson.M{"movie_id": movieID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการค้นหาตารางรอบฉาย"})
		return
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &showtimes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการแกะข้อมูลรอบฉาย"})
		return
	}

	c.JSON(http.StatusOK, showtimes)
}

// GetShowtimeSeats คำนวณผังและสถานะที่นั่ง (เก้าอี้ A1-J12) ทั้งหมดของรอบฉายภาพยนตร์แบบเรียลไทม์
// โดยควบรวมข้อมูลจาก 2 แหล่ง:
// 1) ประวัติการจองสำเร็จและจองค้างชำระเงินที่จดบันทึกไว้ถาวรใน MongoDB
// 2) สภาพการล็อกจองชั่วคราวความไวสูงในปัจจุบันที่ดึงจากหน่วยความจำแคชของ Redis
func (m *MovieController) GetShowtimeSeats(c *gin.Context) {
	showtimeIDStr := c.Param("id")
	showtimeID, err := primitive.ObjectIDFromHex(showtimeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "รหัสรอบฉายไม่ถูกต้อง"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. ดึงรายละเอียดรอบฉายหลัก เพื่อตรวจสอบความมีอยู่จริงในระบบ
	var showtime models.Showtime
	err = config.DB.Collection("showtimes").FindOne(ctx, bson.M{"_id": showtimeID}).Decode(&showtime)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบรอบฉายที่คุณเลือก"})
		return
	}

	// 2. ดึงประวัติที่ถูกบันทึกสำเร็จหรือติดล็อกในฐานข้อมูล MongoDB
	var dbBookings []models.Booking
	cursor, err := config.DB.Collection("bookings").Find(ctx, bson.M{
		"showtime_id": showtimeID,
		// คัดมาเฉพาะที่ชำระสำเร็จแล้ว หรือที่ยังล็อกอยู่ (ไม่นำรอบจองที่หมดอายุ หรือยกเลิกแล้วมารวม)
		"status": bson.M{"$in": []string{"success", "locked"}},
	})
	if err == nil {
		_ = cursor.All(ctx, &dbBookings)
		cursor.Close(ctx)
	}

	// 3. ดึงเก้าอี้ที่กำลังถูกแย่งกดล็อกอยู่ในฝั่งหน่วยความจำแคช Redis ในเสี้ยววินาทีปัจจุบัน
	redisLocks, err := m.lockService.GetLockedSeats(ctx, showtimeIDStr)
	if err != nil {
		log.Printf("เกิดข้อผิดพลาดในการตรวจสอบล็อกของที่นั่งบน Redis: %v", err)
		// ดำเนินการต่อโดยยอมใช้ข้อมูลฐานข้อมูลไปก่อน เพื่อไม่ให้หน้าเว็บล่ม (Fail Open เฉพาะกรณีแคชขัดข้อง)
		redisLocks = make(map[string]string)
	}

	// 4. ผนวกแผนผังที่นั่งทั้งหมด 120 ตัว (A1-J12)
	seatsStatus := make(map[string]string)
	seatsOwners := make(map[string]string) // คอยจดจำว่าเก้าอี้แต่ละตัวเป็นของ User_ID คนไหน

	// ก) ตั้งต้นเก้าอี้ทุกตัวให้มีสถานะเป็น "available" (ว่าง)
	rows := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
	for _, r := range rows {
		for c := 1; c <= 12; c++ {
			seatName := r + string(rune(48+c)) // วิธีสร้างชื่อเก้าอี้ (เราแปลงเป็นฟอร์แมต A1, A2...)
			if c > 9 {
				// ปรับเลขสองหลักให้ถูกต้อง
				if c == 10 {
					seatName = r + "10"
				} else if c == 11 {
					seatName = r + "11"
				} else {
					seatName = r + "12"
				}
			} else {
				seatName = r + string(rune(48+c))
			}
			seatsStatus[seatName] = "available"
		}
	}

	// ข) ดึงเก้าอี้ที่ชำระเงินเรียบร้อยแล้วใน MongoDB ให้กลายเป็นสถานะ "booked" (จองถาวร)
	for _, b := range dbBookings {
		for _, seat := range b.Seats {
			if b.Status == "success" {
				seatsStatus[seat] = "booked"
				seatsOwners[seat] = b.UserID
			} else if b.Status == "locked" {
				// จดจำว่าที่นั่งถูกล็อกโดยใครจากการจองในฐานข้อมูล
				seatsStatus[seat] = "locked"
				seatsOwners[seat] = b.UserID
			}
		}
	}

	// ค) ดึงเก้าอี้ที่ถูกจับจองในระดับ Redis แคช ลอกทับอีกทีเพื่อความสดใหม่สูงสุด (Real-time Status)
	for seat, userID := range redisLocks {
		// หากที่นั่งยังไม่ได้ขายสำเร็จ ให้ถือว่ากำลังถูกล็อกอยู่ ณ ปัจจุบัน
		if seatsStatus[seat] != "booked" {
			seatsStatus[seat] = "locked"
			seatsOwners[seat] = userID
		}
	}

	// 5. ส่งผลลัพธ์รอบการตรวจสอบกลับหาหน้าบ้าน
	c.JSON(http.StatusOK, gin.H{
		"showtime": showtime,
		"seats":    seatsStatus,
		"owners":   seatsOwners,
	})
}
