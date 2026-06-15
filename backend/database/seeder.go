package database

import (
	"context"
	"log"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// SeedData ทำการตรวจสอบฐานข้อมูล หากว่างเปล่าจะเติมข้อมูลจำลองที่พร้อมใช้งานให้ทันที
func SeedData() {
	// ตั้งกำหนดเวลาไม่เกิน 20 วินาทีในการทำรายการ Seeding
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// ----------------------------------------------------
	// 1. ตรวจสอบและสร้างข้อมูลผู้ใช้งานจำลอง (Users)
	// ----------------------------------------------------
	userCol := config.DB.Collection("users")
	count, err := userCol.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("เกิดข้อผิดพลาดในการตรวจสอบผู้ใช้งาน: %v", err)
		return
	}

	// หากยังไม่มีสมาชิกในตารางข้อมูลเลย ให้สร้างข้อมูลชุดเริ่มต้นขึ้นมา
	if count == 0 {
		log.Println("Database Seeder: กำลังเตรียมสร้างข้อมูลผู้ใช้งานตั้งต้น...")

		mockUsers := []models.User{
			{
				ID:        primitive.NewObjectID(),
				Email:     "john.doe@gmail.com",
				Name:      "John Doe",
				Role:      "user",
				Avatar:    "https://images.unsplash.com/photo-1535713875002-d1d0cf377fde?q=80&w=150",
				CreatedAt: time.Now(),
			},
			{
				ID:        primitive.NewObjectID(),
				Email:     "jane@gmail.com",
				Name:      "Jane Doe",
				Role:      "user",
				Avatar:    "https://images.unsplash.com/photo-1494790108377-be9c29b29330?q=80&w=150",
				CreatedAt: time.Now(),
			},
			{
				ID:        primitive.NewObjectID(),
				Email:     "bob@gmail.com",
				Name:      "Bob Smith",
				Role:      "user",
				Avatar:    "https://images.unsplash.com/photo-1570295999919-56ceb5ecca61?q=80&w=150",
				CreatedAt: time.Now(),
			},
			{
				ID:        primitive.NewObjectID(),
				Email:     "admin@cinema.com",
				Name:      "Cinema Admin",
				Role:      "admin",
				Avatar:    "https://images.unsplash.com/photo-1472099645785-5658abf4ff4e?q=80&w=150",
				CreatedAt: time.Now(),
			},
		}

		// วนลูปบันทึกผู้ใช้จำลองทีละคนลงไปใน Database
		for _, u := range mockUsers {
			_, err := userCol.InsertOne(ctx, u)
			if err != nil {
				log.Printf("ผิดพลาดระหว่างเซ็ตผู้ใช้ %s: %v", u.Email, err)
			}
		}
		log.Println("Database Seeder: สร้างผู้ใช้งานจำลองสำเร็จจำนวน 4 บัญชี!")
	}

	// ----------------------------------------------------
	// 2. ตรวจสอบและสร้างข้อมูลภาพยนตร์ (Movies) และรอบฉาย (Showtimes)
	// ----------------------------------------------------
	movieCol := config.DB.Collection("movies")
	showtimeCol := config.DB.Collection("showtimes")

	movieCount, err := movieCol.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("ผิดพลาดระหว่างตรวจดูภาพยนตร์: %v", err)
		return
	}

	// หากไม่มีหนังเลยให้สร้างข้อมูลภาพยนตร์ขึ้นมาใหม่
	if movieCount == 0 {
		log.Println("Database Seeder: ไม่พบข้อมูลภาพยนตร์ กำลังทำประชากรข้อมูลภาพยนตร์...")

		// รายการหนังไทยยอดนิยมที่เตรียมไว้ตามคำขอผู้สมัครฟูลสแต็ก
		thaiMovies := []models.Movie{
			{
				ID:       primitive.NewObjectID(),
				Title:    "หลานม่า (How to Make Millions Before Grandma Dies)",
				Rating:   "G",
				Duration: "2h 7m",
				ImageURL: "/posters/lanma.png", // โปสเตอร์หนังหลานม่า - ดราม่าครอบครัวอบอุ่น
			},
			{
				ID:       primitive.NewObjectID(),
				Title:    "สัปเหร่อ (The Undertaker)",
				Rating:   "15+",
				Duration: "2h 10m",
				ImageURL: "/posters/sapperor.png", // โปสเตอร์สัปเหร่อ - สยองขวัญชนบทอีสาน
			},
			{
				ID:       primitive.NewObjectID(),
				Title:    "พี่มาก..พระโขนง (Pee Mak)",
				Rating:   "PG-13",
				Duration: "1h 55m",
				ImageURL: "/posters/peemak.png", // โปสเตอร์พี่มาก - ตลกผีย้อนยุค
			},
			{
				ID:       primitive.NewObjectID(),
				Title:    "ธี่หยด (Death Whisperer)",
				Rating:   "R",
				Duration: "2h 1m",
				ImageURL: "/posters/theeyod.png", // โปสเตอร์ธี่หยด - สยองขวัญไสยศาสตร์
			},
		}

		for _, m := range thaiMovies {
			_, err := movieCol.InsertOne(ctx, m)
			if err != nil {
				log.Printf("ใส่ข้อมูลหนังผิดพลาด: %v", err)
			}
		}
		log.Println("Database Seeder: สร้างภาพยนตร์เริ่มต้นสำเร็จ!")
	}

	// ดึงรายการภาพยนตร์ทั้งหมดในระบบเพื่อนำมาสร้างรอบฉาย
	var movies []models.Movie
	cursor, err := movieCol.Find(ctx, bson.M{})
	if err == nil {
		_ = cursor.All(ctx, &movies)
		cursor.Close(ctx)
	}

	// เคลียร์รอบฉายและข้อมูลการจองเดิมออกทั้งหมด เพื่อให้เกิดการอัปเดตรอบฉาย 3 วันนับจากวันนี้ในทุกวันที่รัน
	log.Println("Database Seeder: กำลังเคลียร์และสร้างรอบฉายใหม่สำหรับ 3 วันล่าสุดนับจากวันนี้...")
	_, _ = showtimeCol.DeleteMany(ctx, bson.M{})
	_, _ = config.DB.Collection("bookings").DeleteMany(ctx, bson.M{})

	// กำหนดเวลาฉายมาตรฐาน
	showTimes := []string{"11:00", "13:30", "16:00", "19:00", "21:30"}

	// สร้างรอบฉายสำหรับแต่ละเรื่องล่วงหน้า 3 วัน (วันนี้, พรุ่งนี้, มะรืนนี้)
	for _, m := range movies {
		for i := 0; i < 3; i++ {
			// คำนวณวันเวลานับตามความสัมพันธ์
			dateStr := time.Now().AddDate(0, 0, i).Format("2006-01-02")

			// ในแต่ละวัน สร้างรอบเวลาฉายที่แตกต่างกัน
			for _, t := range showTimes {
				st := models.Showtime{
					ID:      primitive.NewObjectID(),
					MovieID: m.ID,
					Date:    dateStr,
					Time:    t,
					Screen:  "Screen 4", // ใช้เป็นโรงที่ 4 ตามหน้าภาพ Mockup ตัวอย่าง
					Price:   120,        // ราคาตั๋วใบละ 120 บาท
				}

				_, err := showtimeCol.InsertOne(ctx, st)
				if err != nil {
					log.Printf("ผิดพลาดระหว่างทำรอบฉายสำหรับ %s วันที่ %s: %v", m.Title, dateStr, err)
				}
			}
		}
	}

	log.Println("Database Seeder: อัปเดตรอบฉาย 3 วันสำเร็จเรียบร้อย!")
}
