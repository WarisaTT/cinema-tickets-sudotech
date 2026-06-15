package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/controllers"
	"cinemaTicket/backend/database"
	"cinemaTicket/backend/middleware"
	"cinemaTicket/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// CORSConfig Middleware ตั้งค่าความปลอดภัยและการสื่อสารของพอร์ตเชื่อมต่อ (Cross-Origin Resource Sharing)
func CORSConfig() gin.HandlerFunc {
	return func(c *gin.Context) {
		// อนุญาตการเข้าถึงข้อมูลจากภายนอกโดเมนที่เรียกใช้เว็บเบราว์เซอร์
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		// ดักตรวจกรณีคำร้องขอประเภท PREFLIGHT (OPTIONS request) ให้ตอบตกลงผ่านไปได้เลยทันที
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func main() {
	log.Println("--- เริ่มการบูตระบบเซิร์ฟเวอร์จองตั๋วภาพยนตร์ ---")

	// 1. โหลดข้อมูล Environment Variables จากไฟล์ .env
	if err := godotenv.Load(); err != nil {
		// แสดงเพียงคำแจ้งเตือน หากไม่มีไฟล์ .env (เพราะกรณีรันใน Docker Compose ค่าจะถูกส่งตรงเข้า Environment อยู่แล้ว)
		log.Println("คำเตือน: ไม่พบไฟล์ .env ระบบจะดำเนินการใช้ตัวแปรสภาพแวดล้อมระบบเป็นหลัก")
	}

	// 2. จัดตั้งจุดเชื่อมต่อฐานข้อมูล MongoDB และ Redis
	config.InitDB()
	// สั่งปิดฐานข้อมูลแบบเรียบร้อยเมื่อโปรแกรมสิ้นสุดการทำงานลง
	defer config.CloseDB()

	// 3. ป้อนประชากรข้อมูลตัวแสดงผลภาพยนตร์ไทย รอบฉาย และผู้ใช้จำลอง (Seeding)
	database.SeedData()

	// 4. เตรียมความพร้อมระบบบริการส่วนงาน WebSocket Hub
	services.InitWSHub()

	// 5. สตาร์ท Worker ของระบบคิวข้อความ Message Queue (Redis Pub-Sub) สำหรับดักรอทำงาน Asynchronous
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mqService := services.NewMQService()
	mqService.StartMQWorker(ctx)

	// 6. ริเริ่มระบบตรวจสอบและปลดที่นั่งหมดอายุ (5-minute lock cleanup ticker)
	lockService := services.NewLockService()
	controllers.StartTimeoutChecker(ctx, lockService, mqService)

	// 7. จัดตั้งค่าบริการจัดแจงตัวเราเตอร์ Gin Engine
	// ตั้งโหมดการทำงานของ Gin ตาม Environment
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	// เปิดใช้งาน Middleware คอยควบคุมความก้าวหน้าและการจู่โจมพ่นสแปมระบบ
	router.Use(CORSConfig())
	router.Use(middleware.RateLimitMiddleware())

	// เตรียมการประกาศอินสแตนซ์ของคอนโทรลเลอร์ทั้งหมด
	authCtrl := controllers.NewAuthController()
	movieCtrl := controllers.NewMovieController(lockService)
	bookingCtrl := controllers.NewBookingController(lockService, mqService)
	adminCtrl := controllers.NewAdminController()

	// ----------------------------------------------------
	// 8. ลงทะเบียนเส้นทางเดินรับส่งข้อมูล (API Endpoint Routes)
	// ----------------------------------------------------
	api := router.Group("/api")
	{
		// --- เส้นทางแบบสาธารณะ ไม่ว่าใครก็เรียกดูได้ (Public Routes) ---
		// ระบบล็อกอินจำลองแบบเลือกไอดี
		api.POST("/auth/mock-login", authCtrl.MockLogin)
		// เส้นทางเตรียมล็อกอิน Google OAuth จริง
		api.GET("/auth/google", authCtrl.GoogleLoginRedirect)
		api.GET("/auth/callback", authCtrl.GoogleLoginCallback)
		// เส้นทางเข้าสู่ระบบผ่าน Firebase ID Token จริง
		api.POST("/auth/firebase", authCtrl.FirebaseLogin)

		// รายการแสดงข้อมูลโรงภาพยนตร์
		api.GET("/movies", movieCtrl.GetMovies)
		api.GET("/movies/:movie_id/showtimes", movieCtrl.GetMovieShowtimes)
		api.GET("/showtimes/:id/seats", movieCtrl.GetShowtimeSeats)
		api.GET("/showtimes/:id", movieCtrl.GetShowtimeSeats)

		// พอร์ตเชื่อมต่อข้อมูล WebSocket เรียลไทม์
		api.GET("/ws/showtimes/:id", func(c *gin.Context) {
			showtimeID := c.Param("id")
			services.ServeWS(c.Writer, c.Request, showtimeID)
		})

		// --- เส้นทางที่ต้องยืนยันตัวตนก่อนการใช้งาน (Authenticated Routes) ---
		authRequired := api.Group("/")
		authRequired.Use(middleware.AuthRequired())
		{
			// ข้อมูลโปรไฟล์และออกจากระบบ
			authRequired.GET("/auth/me", authCtrl.GetProfile)
			authRequired.POST("/auth/logout", authCtrl.Logout)

			// ขั้นตอนทำรายการซื้อตั๋ว
			authRequired.GET("/bookings", bookingCtrl.GetMyBookings)
			authRequired.POST("/bookings/lock", bookingCtrl.LockSeats)
			authRequired.POST("/bookings/:id/payment", bookingCtrl.ConfirmPayment)
			authRequired.POST("/bookings/:id/cancel", bookingCtrl.CancelBooking)
			authRequired.GET("/bookings/:id", bookingCtrl.GetBookingDetails)
		}

		// --- เส้นทางเฉพาะสำหรับแอดมินเท่านั้น (Admin-Only Routes) ---
		adminOnly := api.Group("/admin")
		adminOnly.Use(middleware.AuthRequired(), middleware.AdminOnly())
		{
			adminOnly.GET("/bookings", adminCtrl.GetBookings)
			adminOnly.GET("/audit-logs", adminCtrl.GetAuditLogs)
		}
	}

	// 9. ตั้งค่า HTTP Server เพื่อควบคุมกระบวนการเปิดปิดอย่างเป็นระบบ (Graceful Shutdown)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// รัน Web Server แยกเป็น Goroutine เพื่อไม่ให้ไปบล็อกปุ่มรับคิวการส่งสัญญาณปิดระบบ (SIGINT/SIGTERM)
	go func() {
		log.Printf("เซิร์ฟเวอร์หลังบ้าน Go API กำลังทำงานที่พอร์ต %s...", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("เกิดข้อผิดพลาดรุนแรงในการสตาร์ทเซิร์ฟเวอร์: %v", err)
		}
	}()

	// รอรับสัญญาณขัดจังหวะเพื่อทำล้างระบบอย่างมีอารยชน (Graceful Shutdown)
	<-ctx.Done()

	log.Println("--- ได้รับสัญญาณปิดโปรแกรม... กำลังเตรียมปิดการเชื่อมต่อทั้งหมดแบบปลอดภัย ---")

	// ตั้งเวลาหน่วงให้เซิร์ฟเวอร์เคลียร์งานที่ค้างอยู่ไม่เกิน 5 วินาทีก่อนยอมรับการปิดสนิท
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("เกิดข้อผิดพลาดในการหยุด Web Server: %v", err)
	}

	log.Println("ระบบหลังบ้านเซิร์ฟเวอร์ Go API สิ้นสุดการทำงานลงอย่างสมบูรณ์แบบเรียบร้อยแล้ว!")
}
