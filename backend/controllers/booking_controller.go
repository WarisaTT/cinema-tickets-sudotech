package controllers

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/models"
	"cinemaTicket/backend/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// BookingController ตัวควบคุมตรรกะการจองตั๋วหนัง การจ่ายเงิน และการเคลียร์เวลา
type BookingController struct {
	lockService *services.LockService
	mqService   *services.MQService
}

// NewBookingController ฟังก์ชันสร้าง BookingController พร้อมแนบบริการระบบเกี่ยวข้อง
func NewBookingController(lockService *services.LockService, mqService *services.MQService) *BookingController {
	return &BookingController{
		lockService: lockService,
		mqService:   mqService,
	}
}

// generateBookingID สร้างรหัสการจองในรูปแบบประณีต สะอาด เช่น #BK20260610-184752 (ปีเดือนวัน-เลขสุ่มหกหลัก)
func generateBookingID() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	dateStr := time.Now().Format("20060102")
	randomNum := r.Intn(1000000)
	return fmt.Sprintf("#BK%s-%06d", dateStr, randomNum)
}

// LockSeats ทำการขอล็อกเก้าอี้และสร้างสถานะการจองค้างชำระเงินชั่วคราว
func (b *BookingController) LockSeats(c *gin.Context) {
	// ดึงไอดีผู้ใช้ที่ผ่านการเข้าสู่ระบบสำเร็จใน JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณาเข้าสู่ระบบก่อนล็อกที่นั่ง"})
		return
	}

	// รับค่ารายการที่นั่งและไอดีรอบฉายจากฝั่งหน้าบ้าน
	var req struct {
		ShowtimeID string   `json:"showtime_id" binding:"required"`
		Seats      []string `json:"seats" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ข้อมูลการส่งคำขอจองเก้าอี้ไม่ครบถ้วน"})
		return
	}

	// ตรวจสอบความถูกต้องและแปลงประเภทข้อมูล ShowtimeID
	showtimeObjectID, err := primitive.ObjectIDFromHex(req.ShowtimeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "รหัสรอบฉายภาพยนตร์ไม่ถูกต้อง"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. ตรวจสอบรายละเอียดรอบฉายเพื่อนำราคาตั๋วมาคิดคำนวณยอดเงิน
	var showtime models.Showtime
	err = config.DB.Collection("showtimes").FindOne(ctx, bson.M{"_id": showtimeObjectID}).Decode(&showtime)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบรอบฉายที่ระบุ"})
		return
	}

	// 2. ตรวจสอบกับฐานข้อมูล MongoDB เพื่อเช็กว่าเก้าอี้ที่เลือกนี้ มีรายการใดจองสำเร็จ (success) ไปแล้วหรือไม่
	var conflictBooking models.Booking
	err = config.DB.Collection("bookings").FindOne(ctx, bson.M{
		"showtime_id": showtimeObjectID,
		"seats":       bson.M{"$in": req.Seats},
		"status":      "success",
	}).Decode(&conflictBooking)

	// หากพบว่ามีตั๋วที่ขายออกไปเรียบร้อยแล้ว ให้สกัดกั้นทันที (Double Booking Protection)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "ขออภัย มีบางที่นั่งถูกจองสำเร็จไปเรียบร้อยแล้วโดยผู้ใช้อื่น กรุณาเลือกที่นั่งใหม่อีกครั้ง"})
		return
	}

	// 3. เริ่มขั้นตอนสำคัญ: ขอล็อกที่นั่งความเร็วสูงระดับ Distributed Lock ด้วย Redis Client (ส่งผ่าน Lua Script)
	// ตั้งเวลาล็อกความยาว 5 นาที (300 วินาที)
	lockDuration := 5 * time.Minute
	locked, err := b.lockService.AcquireSeatsLock(ctx, req.ShowtimeID, req.Seats, userID.(string), lockDuration)
	if err != nil {
		log.Printf("เกิดข้อผิดพลาดในการล็อกที่นั่งบน Redis: %v", err)
		// ส่งเหตุการณ์ system_error ไปยัง MQ
		sysEvent := services.MQEvent{
			Type:       "system_error",
			BookingID:  "REDIS_ERROR",
			ShowtimeID: req.ShowtimeID,
			Seats:      req.Seats,
			UserID:     userID.(string),
			Timestamp:  time.Now(),
		}
		_ = b.mqService.PublishBookingEvent(ctx, sysEvent)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดปัญหาขัดข้องในระบบตรวจสอบล็อกที่นั่ง"})
		return
	}

	// หากล็อกไม่สำเร็จ (แสดงว่ามีผู้อื่นชิงจดจองในหน่วยความจำ Redis อยู่ก่อนแล้ว)
	if !locked {
		// ส่งเหตุการณ์ lock_fail ไปยัง MQ
		failEvent := services.MQEvent{
			Type:       "lock_fail",
			BookingID:  "CONFLICT",
			ShowtimeID: req.ShowtimeID,
			Seats:      req.Seats,
			UserID:     userID.(string),
			Timestamp:  time.Now(),
		}
		_ = b.mqService.PublishBookingEvent(ctx, failEvent)

		c.JSON(http.StatusConflict, gin.H{"error": "ที่นั่งดังกล่าวอยู่ระหว่างขั้นตอนจองโดยผู้ใช้อื่น กรุณาทำรายการใหม่ในภายหลัง"})
		return
	}

	// 4. เมื่อล็อกในระดับแคช Redis สำเร็จ ให้สร้างประวัติการจองและล็อกไว้ที่ฝั่งฐานข้อมูล MongoDB
	bookingID := generateBookingID()
	totalAmount := len(req.Seats) * showtime.Price

	newBooking := models.Booking{
		ID:         bookingID,
		ShowtimeID: showtimeObjectID,
		UserID:     userID.(string),
		Seats:      req.Seats,
		Amount:     totalAmount,
		Status:     "locked",
		LockedAt:   time.Now(),
		CreatedAt:  time.Now(),
	}

	_, err = config.DB.Collection("bookings").InsertOne(ctx, newBooking)
	if err != nil {
		// หากบันทึกฝั่ง DB ล้มเหลว ต้องทำการคลายล็อกฝั่ง Redis ทันทีเพื่อความสอดคล้องข้อมูล (Rollback)
		_ = b.lockService.ReleaseSeatsLock(ctx, req.ShowtimeID, req.Seats, userID.(string))
		
		// ส่งเหตุการณ์ system_error ไปยัง MQ
		sysEvent := services.MQEvent{
			Type:       "system_error",
			BookingID:  bookingID,
			ShowtimeID: req.ShowtimeID,
			Seats:      req.Seats,
			UserID:     userID.(string),
			Timestamp:  time.Now(),
		}
		_ = b.mqService.PublishBookingEvent(ctx, sysEvent)

		c.JSON(http.StatusInternalServerError, gin.H{"error": "บันทึกข้อมูลการจองลงฐานข้อมูลไม่สำเร็จ"})
		return
	}

	// 5. ส่งเหตุการณ์การจองค้างไว้เข้าไปยัง Message Queue เพื่อส่งสัญญาณกระตุ้นระบบภายนอก (Real-time WS, Logs)
	mqEvent := services.MQEvent{
		Type:       "lock",
		BookingID:  bookingID,
		ShowtimeID: req.ShowtimeID,
		Seats:      req.Seats,
		UserID:     userID.(string),
		Timestamp:  time.Now(),
	}
	_ = b.mqService.PublishBookingEvent(ctx, mqEvent)

	// ส่งกลับข้อมูลตั๋วพร้อมบอกให้หน้าบ้านจำเวลานับถอยหลังในการโอนชำระเงิน
	c.JSON(http.StatusCreated, gin.H{
		"message":      "ล็อกที่นั่งเรียบร้อยแล้ว มีเวลาชำระเงิน 5 นาที",
		"booking_id":   bookingID,
		"seats":        req.Seats,
		"amount":       totalAmount,
		"countdown_s":  300,
	})
}

// ConfirmPayment ยืนยันการรับเงิน โอนสิทธิ์จากล็อกชั่วคราวให้เป็นจองเสร็จสิ้นถาวร
func (b *BookingController) ConfirmPayment(c *gin.Context) {
	bookingID := c.Param("id")
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณาเข้าสู่ระบบ"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. ตรวจค้นข้อมูลการจองในฐานข้อมูล
	var booking models.Booking
	err := config.DB.Collection("bookings").FindOne(ctx, bson.M{"_id": bookingID}).Decode(&booking)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบรายการจองนี้"})
		return
	}

	// ตรวจสอบว่าผู้ทำรายการชำระเป็นเจ้าของตัวจริงหรือไม่ เพื่อระบบความปลอดภัย (Security Check)
	if booking.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "คุณไม่มีสิทธิ์ในการชำระเงินของรายการจองนี้"})
		return
	}

	// หากตั๋วหมดเวลาล็อกไปแล้วหรือถูกยกเลิกแล้ว
	if booking.Status != "locked" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ไม่สามารถชำระเงินได้เนื่องจากสถานะรายการไม่ใช่รอดำเนินการ (หมดเวลาชำระเงิน)"})
		return
	}

	// 2. ใช้เทคนิคแก้ Concurrency ด้วย Atomic Update ใน MongoDB
	// อัปเดตสถานะจาก "locked" เป็น "success" เท่านั้น หากสถานะเปลี่ยนไปแล้วจะไม่มีการแก้ซ้ำเด็ดขาด
	result, err := config.DB.Collection("bookings").UpdateOne(
		ctx,
		bson.M{"_id": bookingID, "status": "locked"},
		bson.M{"$set": bson.M{"status": "success"}},
	)
	if err != nil || result.ModifiedCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ชำระเงินล้มเหลว รายการจองอาจถูกจำหน่ายหมดอายุไปก่อนหน้าเสี้ยววินาที"})
		return
	}

	// 3. ปลดล็อกที่นั่งความเร็วสูงออกจากระบบหน่วยความจำชั่วคราวของ Redis
	// เพื่อคืนแรมระบบ และเนื่องจากสถานะใน MongoDB กลายเป็น "success" แล้ว เก้าอี้เหล่านี้จะถูกจองอย่างถาวรโดยอัตโนมัติ
	_ = b.lockService.ReleaseSeatsLock(ctx, booking.ShowtimeID.Hex(), booking.Seats, userID.(string))

	// 4. ส่งเหตุการณ์ "success" ไปยังระบบคิวข้อความ MQ
	mqEvent := services.MQEvent{
		Type:       "success",
		BookingID:  bookingID,
		ShowtimeID: booking.ShowtimeID.Hex(),
		Seats:      booking.Seats,
		UserID:     userID.(string),
		Timestamp:  time.Now(),
	}
	_ = b.mqService.PublishBookingEvent(ctx, mqEvent)

	c.JSON(http.StatusOK, gin.H{
		"message":    "ชำระเงินและยืนยันการจองตั๋วสำเร็จแล้ว!",
		"booking_id": bookingID,
		"status":     "success",
	})
}

// CancelBooking สั่งยกเลิกการล็อกจองและคืนเก้าอี้กลับเข้าสู่สถานะว่างทันที
func (b *BookingController) CancelBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณาเข้าสู่ระบบ"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var booking models.Booking
	err := config.DB.Collection("bookings").FindOne(ctx, bson.M{"_id": bookingID}).Decode(&booking)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบรายการจองตั๋ว"})
		return
	}

	// ป้องกันสิทธิ์ความปลอดภัย ตรวจความเป็นเจ้าของ
	if booking.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "คุณไม่มีสิทธิ์ในการยกเลิกรายการจองนี้"})
		return
	}

	if booking.Status != "locked" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ยกเลิกไม่ได้ เนื่องจากสถานะการจองไม่ใช่รอดำเนินการ"})
		return
	}

	// อัปเดตสถานะใน MongoDB อะตอมมิก
	result, err := config.DB.Collection("bookings").UpdateOne(
		ctx,
		bson.M{"_id": bookingID, "status": "locked"},
		bson.M{"$set": bson.M{"status": "cancelled"}},
	)
	if err != nil || result.ModifiedCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ยกเลิกรายการล้มเหลว"})
		return
	}

	// ปล่อยล็อกเก้าอี้ใน Redis
	_ = b.lockService.ReleaseSeatsLock(ctx, booking.ShowtimeID.Hex(), booking.Seats, userID.(string))

	// ส่งข้อมูลเข้า MQ บันทึกและยกเลิกผัง
	mqEvent := services.MQEvent{
		Type:       "cancelled",
		BookingID:  bookingID,
		ShowtimeID: booking.ShowtimeID.Hex(),
		Seats:      booking.Seats,
		UserID:     userID.(string),
		Timestamp:  time.Now(),
	}
	_ = b.mqService.PublishBookingEvent(ctx, mqEvent)

	// ส่งข้อมูล seat_released เข้า MQ เพื่อทำ Async Audit Log
	releaseEvent := services.MQEvent{
		Type:       "seat_released",
		BookingID:  bookingID,
		ShowtimeID: booking.ShowtimeID.Hex(),
		Seats:      booking.Seats,
		UserID:     userID.(string),
		Timestamp:  time.Now(),
	}
	_ = b.mqService.PublishBookingEvent(ctx, releaseEvent)

	c.JSON(http.StatusOK, gin.H{
		"message": "ยกเลิกรายการและปลดล็อกที่นั่งเรียบร้อยแล้ว",
	})
}

// StartTimeoutChecker เริ่มตัวรันเบื้องหลังสแกนรอบจองที่กรอกรหัสจ่ายเงินไม่ทันภายใน 5 นาที เพื่อเคลียร์ที่นั่ง
func StartTimeoutChecker(ctx context.Context, ls *services.LockService, mq *services.MQService) {
	// ตั้งรอบเวลาการทำงานทุก 5 วินาทีในการกวาดล้างข้อมูลหมดอายุ
	ticker := time.NewTicker(5 * time.Second)

	log.Println("ระบบดูแลรักษาความปลอดภัย: ตัวสแกนเวลากำลังทำงานตรวจหาล็อกหมดอายุ...")

	go func() {
		for {
			select {
			case <-ticker.C:
				dbCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				// คำนวณเวลาที่ถือว่าหมดอายุ (ล็อกมาก่อนหน้านี้ 5 นาทีแล้วยังไม่จ่ายเงิน)
				timeoutThreshold := time.Now().Add(-5 * time.Minute)

				var expiredBookings []models.Booking
				// ดึงรายการจองทั้งหมดที่เป็นล็อกไว้ และเวลาสร้างน้อยกว่าเกณฑ์ที่กำหนด
				cursor, err := config.DB.Collection("bookings").Find(dbCtx, bson.M{
					"status":    "locked",
					"locked_at": bson.M{"$lt": timeoutThreshold},
				})

				if err == nil {
					_ = cursor.All(dbCtx, &expiredBookings)
					cursor.Close(dbCtx)
				}

				// วนลูปประมวลผลยกเลิกและคลายที่นั่งให้ตั๋วที่หมดเวลาทีละใบ
				for _, eb := range expiredBookings {
					// อัปเดตสถานะตั๋วใบนั้นให้เป็นหมดอายุ "timeout" แบบอะตอมมิก เพื่อไม่ให้ชนกับการชำระเงินที่กดเข้ามาพร้อมกัน
					res, updateErr := config.DB.Collection("bookings").UpdateOne(
						dbCtx,
						bson.M{"_id": eb.ID, "status": "locked"},
						bson.M{"$set": bson.M{"status": "timeout"}},
					)

					if updateErr == nil && res.ModifiedCount > 0 {
						log.Printf("ระบบความปลอดภัย: รายการจอง %s หมดอายุลงแล้ว คืนเก้าอี้สู่ระบบ", eb.ID)

						// ปล่อยที่นั่งบน Redis แคช
						_ = ls.ReleaseSeatsLock(dbCtx, eb.ShowtimeID.Hex(), eb.Seats, eb.UserID)

						// ส่งอีเวนต์ timeout ไปให้บอรดแคสต์บอกให้ทุกคนเห็นหน้าผังที่นั่งเป็นว่าง (AVAILABLE) อีกครั้งผ่าน MQ
						mqEvent := services.MQEvent{
							Type:       "timeout",
							BookingID:  eb.ID,
							ShowtimeID: eb.ShowtimeID.Hex(),
							Seats:      eb.Seats,
							UserID:     eb.UserID,
							Timestamp:  time.Now(),
						}
						_ = mq.PublishBookingEvent(dbCtx, mqEvent)

						// ส่งอีเวนต์ seat_released ไปยัง MQ เพื่อบันทึกประวัติล้างผัง
						releaseEvent := services.MQEvent{
							Type:       "seat_released",
							BookingID:  eb.ID,
							ShowtimeID: eb.ShowtimeID.Hex(),
							Seats:      eb.Seats,
							UserID:     eb.UserID,
							Timestamp:  time.Now(),
						}
						_ = mq.PublishBookingEvent(dbCtx, releaseEvent)
					}
				}
				cancel()

			case <-ctx.Done():
				ticker.Stop()
				log.Println("ระบบดูแลความปลอดภัย: สั่งปิดการทำงานตัวกวาดล้างระบบล็อก")
				return
			}
		}
	}()
}

// GetBookingDetails ดึงข้อมูลรายละเอียดของใบจองเดี่ยวเพื่อใช้ยืนยันหน้าบ้าน
func (b *BookingController) GetBookingDetails(c *gin.Context) {
	bookingID := c.Param("id")
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณาเข้าสู่ระบบ"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var booking models.Booking
	err := config.DB.Collection("bookings").FindOne(ctx, bson.M{"_id": bookingID}).Decode(&booking)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบข้อมูลรายการจองตั๋ว"})
		return
	}

	// ระบบความปลอดภัยป้องกันการเจาะส่องใบจองของผู้อื่น
	if booking.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "คุณไม่มีสิทธิ์ในการตรวจสอบใบจองนี้"})
		return
	}

	c.JSON(http.StatusOK, booking)
}

// GetMyBookings ดึงข้อมูลรายการจองทั้งหมดของฉันพร้อมรายละเอียดภาพยนตร์และรอบฉาย
func (b *BookingController) GetMyBookings(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณาเข้าสู่ระบบ"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var pipeline mongo.Pipeline

	// ค้นหาการจองที่เป็นของผู้ใช้งานรายนี้
	pipeline = append(pipeline, bson.D{{Key: "$match", Value: bson.M{"user_id": userID.(string)}}})

	// JOIN ตาราง showtimes
	pipeline = append(pipeline, bson.D{{Key: "$lookup", Value: bson.D{
		{Key: "from", Value: "showtimes"},
		{Key: "localField", Value: "showtime_id"},
		{Key: "foreignField", Value: "_id"},
		{Key: "as", Value: "showtime_info"},
	}}})

	pipeline = append(pipeline, bson.D{{Key: "$unwind", Value: bson.D{
		{Key: "path", Value: "$showtime_info"},
		{Key: "preserveNullAndEmptyArrays", Value: true},
	}}})

	// JOIN ตาราง movies
	pipeline = append(pipeline, bson.D{{Key: "$lookup", Value: bson.D{
		{Key: "from", Value: "movies"},
		{Key: "localField", Value: "showtime_info.movie_id"},
		{Key: "foreignField", Value: "_id"},
		{Key: "as", Value: "movie_info"},
	}}})

	pipeline = append(pipeline, bson.D{{Key: "$unwind", Value: bson.D{
		{Key: "path", Value: "$movie_info"},
		{Key: "preserveNullAndEmptyArrays", Value: true},
	}}})

	// จัดเรียงตามวันเวลาล่าสุด
	pipeline = append(pipeline, bson.D{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}})

	cursor, err := config.DB.Collection("bookings").Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการรวมประวัติประมวลผลข้อมูลการจองตั๋ว"})
		return
	}
	defer cursor.Close(ctx)

	type AggregatedBooking struct {
		ID           string             `json:"id" bson:"_id"`
		ShowtimeID   primitive.ObjectID `json:"showtime_id" bson:"showtime_id"`
		UserID       string             `json:"user_id" bson:"user_id"`
		Seats        []string           `json:"seats" bson:"seats"`
		Amount       int                `json:"amount" bson:"amount"`
		Status       string             `json:"status" bson:"status"`
		LockedAt     time.Time          `json:"locked_at" bson:"locked_at"`
		CreatedAt    time.Time          `json:"created_at" bson:"created_at"`
		ShowtimeInfo models.Showtime    `json:"showtime" bson:"showtime_info"`
		MovieInfo    models.Movie       `json:"movie" bson:"movie_info"`
	}

	results := []AggregatedBooking{}
	if err = cursor.All(ctx, &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "แกะกล่องประมวลผลลัพธ์การดึงข้อมูลผิดพลาด"})
		return
	}

	c.JSON(http.StatusOK, results)
}


