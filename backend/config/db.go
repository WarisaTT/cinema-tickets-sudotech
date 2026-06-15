package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoClient อินสแตนซ์ของ MongoDB Client สำหรับเรียกใช้งานตัวเชื่อมต่อหลัก
var MongoClient *mongo.Client

// DB ตัวแปรอ้างอิงถึงฐานข้อมูล MongoDB หลักที่เลือกใช้งาน (ชื่อ 'cinema_db' เป็นต้น)
var DB *mongo.Database

// RedisClient ตัวเชื่อมต่อไปยังระบบ Redis สำหรับใช้ทำ Distributed Lock และ Message Queue Pub-Sub
var RedisClient *redis.Client

// InitDB ทำการเชื่อมต่อไปยังฐานข้อมูล MongoDB และระบบ Redis
func InitDB() {
	// ----------------------------------------------------
	// 1. เชื่อมต่อฐานข้อมูล MongoDB
	// ----------------------------------------------------

	// อ่านค่า MONGO_URI จากตัวแปรสภาพแวดล้อม (Environment Variables) หากไม่มีให้ชี้ไปที่ localhost
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	// อ่านชื่อฐานข้อมูลหลักที่จะเรียกใช้งาน หากไม่มีการระบุไว้ ให้ใช้ชื่อตั้งต้นว่า 'cinema_db'
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "cinema_db"
	}

	// สร้าง Context กำหนดการทำงานไม่เกิน 10 วินาทีในการเชื่อมต่อ เพื่อไม่ให้ระบบค้างถ้าฐานข้อมูลปิดอยู่
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Printf("กำลังเชื่อมต่อไปยัง MongoDB ที่: %s ...", mongoURI)
	// ทำการเชื่อมต่อโดยส่งตัวเลือกการเชื่อมต่อพร้อม URI
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		// หากการเชื่อมต่อขัดข้องอย่างรุนแรง ให้จบโปรแกรมทันทีเพื่อไม่ให้ระบบหลังบ้านเปิดขึ้นมาโดยบันทึกข้อมูลไม่ได้
		log.Fatalf("เชื่อมต่อ MongoDB ล้มเหลว: %v", err)
	}

	// ทดสอบการปิง (Ping) ไปยังฐานข้อมูลเพื่อดูว่าตัวเซิร์ฟเวอร์ตอบรับและทำงานอยู่จริงหรือไม่
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("ปิงหา MongoDB ไม่สำเร็จ: %v", err)
	}

	// บันทึกตัวเชื่อมต่อหลักลงในตัวแปรแบบโกลบอล (Global variables)
	MongoClient = client
	DB = client.Database(dbName)
	log.Println("เชื่อมต่อและทดสอบปิง MongoDB สำเร็จเรียบร้อยแล้ว!")

	// ----------------------------------------------------
	// 2. เชื่อมต่อระบบ Redis
	// ----------------------------------------------------

	// อ่านค่า URI เชื่อมต่อ Redis หากไม่มีการระบุให้ชี้ไปที่ localhost พอร์ตมาตรฐาน 6379
	redisURI := os.Getenv("REDIS_URI")
	if redisURI == "" {
		redisURI = "localhost:6379"
	}

	log.Printf("กำลังเชื่อมต่อไปยัง Redis ที่: %s ...", redisURI)
	// ตั้งค่าตัวเลือกการเชื่อมต่อของ Redis Client
	rdb := redis.NewClient(&redis.Options{
		Addr: redisURI,
	})

	// สร้าง Context สั้นๆ 5 วินาทีในการตรวจสอบความพร้อมการตอบสนองของ Redis
	redisCtx, redisCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer redisCancel()

	// ทดสอบส่งคำสั่ง Ping ไปตรวจสอบสถานะ
	_, err = rdb.Ping(redisCtx).Result()
	if err != nil {
		log.Fatalf("เชื่อมต่อหรือปิง Redis ล้มเหลว: %v", err)
	}

	// บันทึกอินสแตนซ์ Redis ลงตัวแปรโกลบอล
	RedisClient = rdb
	log.Println("เชื่อมต่อและทดสอบปิง Redis สำเร็จเรียบร้อยแล้ว!")
}

// CloseDB จัดการตัดการเชื่อมต่อของฐานข้อมูลทั้งหมดเมื่อเซิร์ฟเวอร์หลังบ้านถูกปิดตัวลงอย่างสงบ
func CloseDB() {
	// ปิดการเชื่อมต่อ MongoDB ถ้าหากมีการเปิดทำงานไว้
	if MongoClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := MongoClient.Disconnect(ctx); err != nil {
			log.Printf("เกิดข้อผิดพลาดระหว่างตัดการเชื่อมต่อ MongoDB: %v", err)
		} else {
			log.Println("ตัดการเชื่อมต่อ MongoDB เรียบร้อยแล้ว")
		}
	}

	// ปิดการเชื่อมต่อ Redis
	if RedisClient != nil {
		if err := RedisClient.Close(); err != nil {
			log.Printf("เกิดข้อผิดพลาดระหว่างปิดระบบ Redis: %v", err)
		} else {
			log.Println("ปิดการเชื่อมต่อ Redis เรียบร้อยแล้ว")
		}
	}
}
