package controllers

import (
	"context"
	"net/http"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// AdminController คอนโทรลเลอร์ควบคุมงานระบบบริหารจัดการของแอดมิน (Admin Panel)
type AdminController struct{}

// NewAdminController ฟังก์ชันสร้างอินสแตนซ์ AdminController
func NewAdminController() *AdminController {
	return &AdminController{}
}

// GetBookings ดึงข้อมูลรายการจองตั๋วทั้งหมดในระบบพร้อมฟิลเตอร์คัดกรองข้อมูลอย่างมีประสิทธิภาพ
// โดยประยุกต์ใช้ MongoDB Aggregation Pipeline เพื่อทำการ JOIN ตารางหลัก (bookings)
// เข้ากับตารางรอบฉาย (showtimes) และตารางภาพยนตร์ (movies) ในคำสั่งเดียว
func (a *AdminController) GetBookings(c *gin.Context) {
	// อ่านค่าฟิลเตอร์ที่ส่งมาจาก Query Parameters ฝั่งหน้าบ้าน
	statusFilter := c.Query("status")
	movieIDFilter := c.Query("movie_id")
	dateFilter := c.Query("date")
	userFilter := c.Query("user_id")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. เริ่มสร้างท่อประมวลผลการรวมข้อมูล (Aggregation Pipeline)
	var pipeline mongo.Pipeline

	// ขั้นที่ 1: ทำการ JOIN ตาราง showtimes โดยเทียบฟิลด์ showtime_id ของการจอง
	pipeline = append(pipeline, bson.D{{Key: "$lookup", Value: bson.D{
		{Key: "from", Value: "showtimes"},
		{Key: "localField", Value: "showtime_id"},
		{Key: "foreignField", Value: "_id"},
		{Key: "as", Value: "showtime_info"},
	}}})

	// แตกแถวข้อมูลที่ JOIN ได้ออกเพื่อพร้อมเรียกใช้ฟิลด์ด้านในตรงๆ ($unwind)
	pipeline = append(pipeline, bson.D{{Key: "$unwind", Value: bson.D{
		{Key: "path", Value: "$showtime_info"},
		{Key: "preserveNullAndEmptyArrays", Value: true}, // เปิดไว้เผื่อกรณีข้อมูลรอบฉายสูญหายเพื่อความทนทาน
	}}})

	// ขั้นที่ 2: ทำการ JOIN ตาราง movies เพื่อดึงชื่อและรูปของหนังไทยมาแสดงผลประกอบประวัติตั๋ว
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

	// 2. สร้างระบบกรองคำข้อมูลด้วย Match ด่านตรวจข้อมูล (Match Stage)
	matchStage := bson.D{}

	// ฟิลเตอร์ตรวจสอบสถานะการจอง (success, timeout, locked...)
	if statusFilter != "" && statusFilter != "All Status" {
		matchStage = append(matchStage, bson.E{Key: "status", Value: statusFilter})
	}

	// ฟิลเตอร์ระบุไอดีภาพยนตร์ที่ต้องการค้นหา
	if movieIDFilter != "" && movieIDFilter != "all" {
		movieObjectID, err := primitive.ObjectIDFromHex(movieIDFilter)
		if err == nil {
			matchStage = append(matchStage, bson.E{Key: "showtime_info.movie_id", Value: movieObjectID})
		}
	}

	// ฟิลเตอร์กรองตามวันที่ของรอบฉาย YYYY-MM-DD
	if dateFilter != "" {
		matchStage = append(matchStage, bson.E{Key: "showtime_info.date", Value: dateFilter})
	}

	// ฟิลเตอร์ค้นหาชื่อ/อีเมลผู้ใช้งานด้วย Regex ค้นหาแบบไม่จำกัดตัวอักษรใหญ่เล็ก (Case Insensitive)
	if userFilter != "" {
		matchStage = append(matchStage, bson.E{Key: "user_id", Value: bson.D{
			{Key: "$regex", Value: userFilter},
			{Key: "$options", Value: "i"},
		}})
	}

	// หากพบว่ามีการกรองข้อมูลจริง ให้ดัน Match Stage เข้าท่อส่งประมวลผล
	if len(matchStage) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: matchStage}})
	}

	// จัดเรียงรายการบันทึกตามวันเวลาจองตั๋วจากล่าสุดย้อนหลังลงไป ($sort)
	pipeline = append(pipeline, bson.D{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}})

	// สั่งยิง Pipeline เข้าทำการประมวลผลที่ฐานข้อมูล MongoDB
	cursor, err := config.DB.Collection("bookings").Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการรวมประวัติประมวลผลข้อมูลการจองตั๋ว"})
		return
	}
	defer cursor.Close(ctx)

	// โครงสร้างข้อมูลชั่วคราวสำหรับรองรับผลลัพธ์การ JOIN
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

	var results []AggregatedBooking
	if err = cursor.All(ctx, &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "แกะกล่องประมวลผลลัพธ์การดึงข้อมูลผิดพลาด"})
		return
	}

	c.JSON(http.StatusOK, results)
}

// GetAuditLogs ดึงรายการประวัติการตรวจสอบความปลอดภัยและความเคลื่อนไหวของระบบหลังบ้าน (Audit Logs)
func (a *AdminController) GetAuditLogs(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var logs []models.AuditLog
	// ดึงรายการประวัติความปลอดภัย และเรียงลำดับจากเหตุการณ์ล่าสุดลงไป (Sort descending)
	// จำกัดจำนวนไว้ 100 แถวเพื่อไม่ให้เป็นภาระต่อหน่วยความจำเครื่อง

	// ค้นหาและเรียงลำดับใน Collections 'audit_logs'
	// (เราดึงผ่าน Find แบบมีเงื่อนไข Options)
	// ในการใช้งานกับ Mongo driver โกสามารถใส่ options.Find().SetSort().SetLimit() ได้สะดวก:
	// เพื่อความง่ายในจุดประสงค์การสัมภาษณ์งาน เราประยุกต์ใช้ Aggregation Pipeline แทน
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$sort", Value: bson.D{{Key: "timestamp", Value: -1}}}},
		bson.D{{Key: "$limit", Value: 100}},
	}

	cursor, err := config.DB.Collection("audit_logs").Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการโหลดประวัติความปลอดภัยระบบ"})
		return
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &logs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "แกะกล่องประวัติความปลอดภัยไม่สำเร็จ"})
		return
	}

	c.JSON(http.StatusOK, logs)
}
