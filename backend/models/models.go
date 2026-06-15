package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User โครงสร้างข้อมูลสำหรับจัดเก็บโปรไฟล์ผู้ใช้งานในระบบจองตั๋วหนัง
type User struct {
	// ID ใช้ประเภท ObjectID ของ MongoDB ในการระบุตัวตนของแต่ละแถวข้อมูลในฐานข้อมูล
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Email เก็บอีเมลของผู้ใช้งานที่ได้จากระบบล็อกอิน (เช่น Google Account) ใช้เป็นตัวระบุตัวตนหลัก
	Email string `bson:"email" json:"email"`
	// Name ชื่อและนามสกุลจริงที่ได้รับจากระบบล็อกอิน
	Name string `bson:"name" json:"name"`
	// Role บทบาทการใช้งานในระบบ เพื่อใช้ทำ Role-Based Access Control (เช่น "user" หรือ "admin")
	Role string `bson:"role" json:"role"`
	// Avatar รูปภาพโปรไฟล์ของผู้ใช้งาน ดึงมาจาก URL ของบัญชีล็อกอิน
	Avatar string `bson:"avatar" json:"avatar"`
	// CreatedAt บันทึกวันเวลาที่บัญชีนี้ถูกสร้างขึ้นมาในระบบ
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// Movie โครงสร้างข้อมูลรายละเอียดเกี่ยวกับภาพยนตร์
type Movie struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Title ชื่อเรื่องภาษาไทยหรือสากลของภาพยนตร์
	Title string `bson:"title" json:"title"`
	// Rating เรทจัดระดับความเหมาะสมของเนื้อหาหนัง เช่น "G", "PG-13", "R", หรือ "15+"
	Rating string `bson:"rating" json:"rating"`
	// Duration ความยาวหรือระยะเวลาฉายของหนังในรูปแบบชั่วโมงและนาที เช่น "2h 10m"
	Duration string `bson:"duration" json:"duration"`
	// ImageURL ลิงก์เก็บรูปหน้าปกภาพยนตร์ที่ใช้แสดงในหน้าเลือกดูหนัง
	ImageURL string `bson:"image_url" json:"image_url"`
}

// Showtime โครงสร้างรอบฉายของภาพยนตร์แต่ละเรื่อง
type Showtime struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// MovieID เชื่อมโยงรอบฉายนี้กับภาพยนตร์ตาม ID
	MovieID primitive.ObjectID `bson:"movie_id" json:"movie_id"`
	// Date วันที่จัดรอบฉายในรูปแบบข้อความ YYYY-MM-DD
	Date string `bson:"date" json:"date"`
	// Time เวลาที่หนังเริ่มฉาย เช่น "16:00"
	Time string `bson:"time" json:"time"`
	// Screen โรงภาพยนตร์ที่ใช้ฉายรอบนี้ เช่น "Screen 4"
	Screen string `bson:"screen" json:"screen"`
	// Price ราคาต่อหนึ่งที่นั่งของรอบนี้ หน่วยเป็นบาท เช่น 120
	Price int `bson:"price" json:"price"`
}

// Booking โครงสร้างข้อมูลตั๋วหรือบันทึกรายละเอียดการจองที่นั่ง
type Booking struct {
	// ID รหัสการจองในรูปแบบข้อความสวยงาม เช่น #BK20260610-000123
	ID string `bson:"_id" json:"id"`
	// ShowtimeID รอบฉายที่ทำการจองตั๋ว
	ShowtimeID primitive.ObjectID `bson:"showtime_id" json:"showtime_id"`
	// UserID ไอดีของผู้ใช้ที่เป็นคนทำรายการจองตั๋วนี้
	UserID string `bson:"user_id" json:"user_id"`
	// Seats ลิสต์รายชื่อที่นั่งที่ถูกจองในรอบนี้ เช่น ["F6", "F7"]
	Seats []string `bson:"seats" json:"seats"`
	// Amount ราคารวมทั้งหมดของการจองในรอบนั้นๆ (คำนวณจากจำนวนที่นั่งคูณด้วยราคาต่อที่นั่ง)
	Amount int `bson:"amount" json:"amount"`
	// Status สถานะการจองปัจจุบัน ได้แก่ "locked" (กำลังล็อกชำระเงิน), "success" (ชำระสำเร็จ), "timeout" (หมดเวลาชำระเงิน), หรือ "cancelled" (ยกเลิกรายการ)
	Status string `bson:"status" json:"status"`
	// LockedAt บันทึกเวลาที่เริ่มต้นล็อกที่นั่ง เพื่อนำไปใช้คำนวณเวลานับถอยหลัง 5 นาทีในการจ่ายเงิน
	LockedAt time.Time `bson:"locked_at" json:"locked_at"`
	// CreatedAt บันทึกวันเวลาที่รายการจองนี้ถูกบันทึกเข้าระบบ
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// AuditLog โครงสร้างข้อมูลบันทึกความปลอดภัยและประวัติเหตุการณ์สำคัญต่าง ๆ ในระบบหลังบ้าน (Audit Logs)
type AuditLog struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Timestamp วันและเวลาที่เกิดเหตุการณ์
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
	// Level ความรุนแรงของระดับล็อก ได้แก่ "INFO", "WARN", หรือ "ERROR"
	Level string `bson:"level" json:"level"`
	// Event ชื่อเรียกประเภทของเหตุการณ์ที่เกิดขึ้น เช่น "Booking Success", "Seat Locked", "Booking Timeout", "Lock Fail"
	Event string `bson:"event" json:"event"`
	// Detail รายละเอียดขยายความ เช่น "BookingID: #BK-12345, Seats: F6, F7"
	Detail string `bson:"detail" json:"detail"`
	// UserID ไอดีของบุคคลที่เกี่ยวข้อง หรือเป็น "System" ถ้าทำรายการโดยระบบหลัก
	UserID string `bson:"user_id" json:"user_id"`
}
