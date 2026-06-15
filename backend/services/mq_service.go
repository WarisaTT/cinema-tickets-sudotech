package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ช่องส่งสัญญาณหลักของระบบ Redis Pub-Sub สำหรับเผยแพร่อีเวนต์ที่เกี่ยวกับการจองตั๋ว
const BookingEventsChannel = "booking_events"

// MQEvent โครงสร้างข้อมูลรายละเอียดของการส่งผ่านเหตุการณ์ในคิวของ Message Queue
type MQEvent struct {
	Type       string    `json:"type"`        // ประเภทของเหตุการณ์: "lock", "success", "timeout", "cancelled"
	BookingID  string    `json:"booking_id"`  // รหัสรายการจอง เช่น #BK20260610-000123
	ShowtimeID string    `json:"showtime_id"` // รอบฉายของตั๋วหนัง
	Seats      []string  `json:"seats"`       // รายการที่นั่งที่จองในครั้งนั้น
	UserID     string    `json:"user_id"`     // ไอดีผู้เกี่ยวข้องในการทำธุรกรรม
	Timestamp  time.Time `json:"timestamp"`   // วันเวลาที่ทำการสร้างเหตุการณ์นี้ขึ้นมา
}

// MQService โครงสร้างบริการหลักสำหรับการรับส่งคิว Message Queue
type MQService struct{}

// NewMQService ฟังก์ชันริเริ่มสร้างบริการ MQService
func NewMQService() *MQService {
	return &MQService{}
}

// PublishBookingEvent ทำหน้าที่ส่ง (Publish) อีเวนต์เกี่ยวกับการจองที่นั่งเข้าไปในระบบ Redis Pub-Sub
func (mq *MQService) PublishBookingEvent(ctx context.Context, event MQEvent) error {
	// แปลงข้อมูลเหตุการณ์จากโมเดลโครงสร้างให้เป็นรูปข้อความ JSON
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// ส่งข้อมูล JSON สตรีมผ่าน Redis ไปยัง Channel ที่กำหนด
	err = config.RedisClient.Publish(ctx, BookingEventsChannel, eventBytes).Err()
	if err != nil {
		log.Printf("การส่งข้อมูลเข้าไปยัง Redis Pub-Sub ผิดพลาด: %v", err)
		return err
	}

	return nil
}

// StartMQWorker เริ่มระบบการทำงานของ Worker เพื่อรอดักรับข้อมูลเหตุการณ์ (Subscribe) จากคิวแล้วประมวลผล
func (mq *MQService) StartMQWorker(ctx context.Context) {
	// ทำการสมัครรับข้อมูล (Subscribe) ทางช่องทางช่องข้อมูลของ Redis
	pubsub := config.RedisClient.Subscribe(ctx, BookingEventsChannel)

	log.Printf("Message Queue: กำลังเปิดทำงาน Worker ดักฟังในช่องทาง '%s'...", BookingEventsChannel)

	// สร้าง Goroutine เพื่อให้การดักรอสัญญาณคิวข้อมูลทำงานเบื้องหลังโดยไม่ขัดขวางการสตาร์ทระบบหลัก
	go func() {
		defer pubsub.Close()

		// ดึงช่องทางรับข้อความเข้ามา
		ch := pubsub.Channel()

		// ลูปดักฟังข้อความคิวข้อมูลสแตนด์บายแบบตลอดเวลา
		for msg := range ch {
			var event MQEvent
			// นำข้อความ JSON ก้อนดิบมาถอดความกลับให้อยู่ในโครงสร้างข้อมูลของ MQEvent
			err := json.Unmarshal([]byte(msg.Payload), &event)
			if err != nil {
				log.Printf("MQ Worker: ไม่สามารถแปลง JSON คิวข้อมูลได้: %v", err)
				continue
			}

			log.Printf("MQ Worker: ได้รับอีเวนต์ประเภท [%s] สำหรับเลขการจอง %s", event.Type, event.BookingID)

			// ----------------------------------------------------
			// ดำเนินงานประมวลผลทีละ Use Case เมื่อดึงข้อความจาก MQ สำเร็จ
			// ----------------------------------------------------

			// 1. ส่งข้อมูลไปอัปเดตที่ผังที่นั่งให้ฝั่งหน้าบ้านได้รับรู้แบบเรียลไทม์ผ่าน WebSocket
			wsEvent := WSEvent{
				Type:       event.Type,
				ShowtimeID: event.ShowtimeID,
				Seats:      event.Seats,
				UserID:     event.UserID,
			}
			// ส่งข้อมูลเข้าฟังก์ชันบรอดแคสต์ WebSocket หลัก
			if GlobalWSHub != nil {
				GlobalWSHub.BroadcastEvent(wsEvent)
			}

			// 2. จัดการบันทึกประวัติการทำงานหลักเข้าระบบ (Async Audit Log ลง MongoDB)
			// โดยเขียนแยกเป็นฟังก์ชัน Asynchronous Goroutine เพื่อลดระยะเวลารอการบันทึกข้อมูลหลักของเซิร์ฟเวอร์
			go mq.asyncInsertAuditLog(event)

			// 3. ปรับตัวจำลองระบบการแจ้งเตือนหาลูกค้า (Mock Notification) เช่น ส่งอีเมล หรือ LINE Notify
			go mq.mockNotificationSender(event)
		}
	}()
}

// asyncInsertAuditLog บันทึกเหตุการณ์ลงฐานข้อมูล MongoDB แบบฉับไว Asynchronous
func (mq *MQService) asyncInsertAuditLog(event MQEvent) {
	// กำหนดบริบทการทำงานสั้นๆ ไม่เกิน 5 วินาทีในการบันทึกเอกสารลง DB
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// แปลงข้อมูลเหตุการณ์ของ MQ ให้พร้อมบันทึกในรูปแบบโมเดล AuditLog
	var logMsg string
	var level string

	switch event.Type {
	case "lock":
		level = "INFO"
		logMsg = "ล็อกที่นั่งรอการชำระเงินชั่วคราว: "
	case "success":
		level = "INFO"
		logMsg = "ชำระเงินและจองตั๋วสำเร็จแล้ว: "
	case "timeout":
		level = "WARN"
		logMsg = "หมดเวลาสำรองที่นั่ง ระบบทำการปลดล็อกเก้าอี้: "
	case "cancelled":
		level = "INFO"
		logMsg = "ยกเลิกรายการจองตั๋วภาพยนตร์: "
	case "seat_released":
		level = "INFO"
		logMsg = "คืนที่นั่งกลับเข้าสู่ระบบเรียบร้อย: "
	case "lock_fail":
		level = "ERROR"
		logMsg = "ล็อกที่นั่งล้มเหลว (เกิดความขัดแย้ง/ชนกัน): "
	case "system_error":
		level = "ERROR"
		logMsg = "ข้อผิดพลาดระบบ (Lock Error / DB Error): "
	default:
		level = "ERROR"
		logMsg = "เกิดเหตุการณ์ไม่ระบุ: "
	}

	audit := models.AuditLog{
		ID:        primitive.NewObjectID(),
		Timestamp: time.Now(),
		Level:     level,
		Event:     event.Type,
		Detail:    logMsg + " BookingID: " + event.BookingID + ", ที่นั่ง: " + formatSeats(event.Seats),
		UserID:    event.UserID,
	}

	// บันทึก Log ลง MongoDB Collection หลัก 'audit_logs'
	_, err := config.DB.Collection("audit_logs").InsertOne(ctx, audit)
	if err != nil {
		log.Printf("ความล้มเหลวระหว่างบันทึก Asynchronous Audit Log: %v", err)
	} else {
		log.Printf("Async Audit Logger: บันทึกข้อมูลประวัติสำเร็จ [%s] - %s", level, audit.Detail)
	}
}

// mockNotificationSender ตัวจำลองการแจ้งเตือนสไตล์ระบบหลังบ้านยักษ์ใหญ่ที่แยกงานไปส่งด้านนอกคิว (เช่น ส่งอีเมลหรือ SMS)
func (mq *MQService) mockNotificationSender(event MQEvent) {
	// ดำเนินการคัดกรองเฉพาะประเภทที่ต้องการส่งแจ้งเตือนลูกค้าเท่านั้น
	switch event.Type {
	case "success":
		// จำลองการใช้เวลาหน่วงส่งเครือข่ายจำลอง 500 มิลลิวินาที
		time.Sleep(500 * time.Millisecond)

		log.Printf(`
=========================================
[MOCK NOTIFICATION SENDER] 📢
ส่งอีเมลยืนยันการจองตั๋วสำเร็จ!
ถึงผู้ใช้: UserID: %s
รหัสจอง: %s
รอบฉายไอดี: %s
ที่นั่งที่จองสำเร็จ: %s
ยอดรวมการจอง: ชำระเรียบร้อยแล้ว
=========================================
`, event.UserID, event.BookingID, event.ShowtimeID, formatSeats(event.Seats))
	case "timeout":
		log.Printf("[MOCK NOTIFICATION SENDER] ⏳ แจ้งเตือน: รายการจอง %s หมดเวลากรอกรหัสชำระเงิน ที่นั่งถูกปล่อยแล้ว", event.BookingID)
	default:
		// no action for other event types
	}
}

// formatSeats แปลงอาเรย์ที่นั่งให้เป็นคำบรรยายสวยงาม เช่น "E6, E7"
func formatSeats(seats []string) string {
	res := ""
	for i, s := range seats {
		if i > 0 {
			res += ", "
		}
		res += s
	}
	return res
}
