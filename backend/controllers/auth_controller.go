package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"cinemaTicket/backend/config"
	"cinemaTicket/backend/middleware"
	"cinemaTicket/backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// AuthController โครงสร้างคอนโทรลเลอร์จัดแจ้งระบบยืนยันตัวตน (Authentication)
type AuthController struct{}

// NewAuthController ฟังก์ชันสร้างอินสแตนซ์ AuthController
func NewAuthController() *AuthController {
	return &AuthController{}
}

// MockLogin ทำการจำลองการเข้าสู่ระบบผ่านบัญชีผู้ใช้ที่คลิกเลือกจากหน้าบ้าน (Mock Login Flow)
// ช่วยให้สามารถเข้าทดสอบสิทธิ์ทั่วไปและแอดมินได้ทันทีโดยไม่ต้องเชื่อมต่ออินเทอร์เน็ตเพื่อดึง Google OAuth
func (a *AuthController) MockLogin(c *gin.Context) {
	// รับข้อมูลอีเมลที่ส่งมาจากฝั่งหน้าบ้าน
	var req struct {
		Email string `json:"email" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุอีเมลเพื่อสิทธิ์เข้าใช้งาน"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	// ค้นหารายชื่อและบทบาทของผู้ใช้ใน MongoDB ด้วยอีเมลที่ส่งเข้ามา
	err := config.DB.Collection("users").FindOne(ctx, bson.M{"email": req.Email}).Decode(&user)
	if err != nil {
		// หากค้นหาไม่พบ แสดงว่าบัญชีดังกล่าวไม่ถูกสถาปนาไว้ในระบบ (Fail Close)
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "ไม่พบบัญชีผู้ใช้จำลองนี้ในระบบ กรุณาลองใช้อีเมลอื่น"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการตรวจสอบข้อมูลระบบหลังบ้าน"})
		}
		return
	}

	// สร้างสิทธิ์การเข้าใช้งานเป็น Token JWT ก้อนความปลอดภัยสูง
	token, err := middleware.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการออกสิทธิ์รักษาความปลอดภัย (JWT)"})
		return
	}

	// ตั้งคุกกี้สไตล์ HttpOnly: ป้องกันการดึงผ่าน JavaScript (XSS-Safe)
	// คุกกี้จะมีเวลาใช้งาน 24 ชั่วโมง และส่งกลับพร้อมการร้องขอในชื่อ 'token'
	c.SetCookie(
		"token",           // ชื่อคุกกี้หลัก
		token,             // รหัส Token JWT
		86400,             // หมดอายุใน 24 ชั่วโมง (วินาที)
		"/",               // เส้นทางที่เข้าถึงคุกกี้ได้ (ทั้งหมด)
		"",                // ชื่อโดเมน (ปล่อยว่างไว้ เพื่อให้ผูกกับ URL ปัจจุบันโดยอัตโนมัติ)
		false,             // Secure flag (ตั้งเป็น false สำหรับการทดสอบในเครื่องโฮสต์แบบ http ธรรมดา)
		true,              // HttpOnly เป็น true เพื่อป้องกันการขโมยสิทธิ์ผ่านแฮ็กเกอร์ XSS
	)

	// ส่งข้อมูลตอบกลับเมื่อทำรายการสำเร็จ
	c.JSON(http.StatusOK, gin.H{
		"message": "เข้าสู่ระบบจำลองสำเร็จเสร็จสิ้น!",
		"user":    user,
	})
}

// GetProfile ทำหน้าที่ดึงประวัติและบทบาทของผู้ใช้งานที่กำลังเชื่อมต่ออยู่ในปัจจุบัน
func (a *AuthController) GetProfile(c *gin.Context) {
	// ดึงคีย์ UserID ที่ได้มาจากการถอดรหัสใน Middleware AuthRequired ก่อนหน้านี้ (ID หรือ Email)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "คุณยังไม่ได้เข้าสู่ระบบ"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	var filter bson.M
	// โหลดโปรไฟล์ผู้ใช้ล่าสุดเพื่อความถูกต้องทางสิทธิ์จากฐานข้อมูล MongoDB ค้นหารองรับทั้ง ObjectID และ Email
	if objID, err := primitive.ObjectIDFromHex(userID.(string)); err == nil {
		filter = bson.M{"_id": objID}
	} else {
		filter = bson.M{"email": userID.(string)}
	}

	err := config.DB.Collection("users").FindOne(ctx, filter).Decode(&user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบข้อมูลโปรไฟล์ผู้ใช้งาน"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Logout ทำลายคุกกี้ที่เก็บ Token JWT ทิ้งเพื่อยุติประวัติการทำงานของผู้ใช้นั้นอย่างสมบูรณ์
func (a *AuthController) Logout(c *gin.Context) {
	// ล้างค่าคุกกี้โดยระบุอายุการใช้งานเป็นติดลบ (-1 วินาที) ทำให้เบราว์เซอร์ลบตัวล็อกคุกกี้ออกทันที
	c.SetCookie("token", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "ออกจากระบบเรียบร้อยแล้ว",
	})
}

// GoogleLoginRedirect จัดเตรียมหน้าล็อกอินเพื่อส่งเบราว์เซอร์ไปที่ Google Authorization Page (สำหรับใช้งานจริง)
func (a *AuthController) GoogleLoginRedirect(c *gin.Context) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")

	// เช็กว่าหากไม่มีการตั้งค่ากุญแจสำคัญไว้ ให้แจ้งเตือนโดยการ Redirect กลับหน้าล็อกอินพร้อมข้อความเตือน
	if clientID == "" {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=google_not_configured")
		return
	}

	// สร้างลิงก์ส่งต่อไปยัง Google Consent Screen สำหรับขอข้อมูลพื้นฐาน (โปรไฟล์, อีเมล)
	googleAuthURL := "https://accounts.google.com/o/oauth2/v2/auth" +
		"?client_id=" + clientID +
		"&redirect_uri=" + redirectURL +
		"&response_type=code" +
		"&scope=https://www.googleapis.com/auth/userinfo.profile+https://www.googleapis.com/auth/userinfo.email" +
		"&state=cinema-ticket-state"

	// สั่งย้ายหน้าต่างผู้ใช้ไปที่ระบบขอสิทธิ์ทันที
	c.Redirect(http.StatusTemporaryRedirect, googleAuthURL)
}

// GoogleLoginCallback รับรหัสชั่วคราวส่งมาจาก Google เพื่อไปแลกข้อมูลผู้ใช้งานจริงและสร้างบัญชีหากไม่เคยลงทะเบียน
func (a *AuthController) GoogleLoginCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=authorization_code_missing")
		return
	}

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")

	if clientID == "" || clientSecret == "" {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=google_not_configured")
		return
	}

	// 1. แลกเปลี่ยน code กับ access token โดยส่ง POST Request ไปยัง Google Token Endpoint
	tokenResp, err := http.PostForm("https://oauth2.googleapis.com/token", url.Values{
		"code":          {code},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"redirect_uri":  {redirectURL},
		"grant_type":    {"authorization_code"},
	})
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_exchange_token")
		return
	}
	defer tokenResp.Body.Close()

	if tokenResp.StatusCode != http.StatusOK {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=google_token_exchange_invalid_status")
		return
	}

	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenData); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_decode_token")
		return
	}

	// 2. ดึงข้อมูล User Profile จาก Google OAuth API
	req, err := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v3/userinfo", nil)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_create_userinfo_request")
		return
	}
	req.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)

	profileResp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_fetch_profile")
		return
	}
	defer profileResp.Body.Close()

	if profileResp.StatusCode != http.StatusOK {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=google_profile_invalid_status")
		return
	}

	var googleUser struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(profileResp.Body).Decode(&googleUser); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_decode_profile")
		return
	}

	// 3. ตรวจค้นและบันทึกผู้ใช้ลง MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User
	err = config.DB.Collection("users").FindOne(ctx, bson.M{"email": googleUser.Email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// สร้างบัญชีผู้ใช้ใหม่
			user = models.User{
				ID:        primitive.NewObjectID(),
				Email:     googleUser.Email,
				Name:      googleUser.Name,
				Role:      "user",
				Avatar:    googleUser.Picture,
				CreatedAt: time.Now(),
			}
			if user.Avatar == "" {
				user.Avatar = "https://images.unsplash.com/photo-1535713875002-d1d0cf377fde?q=80&w=150"
			}
			_, insertErr := config.DB.Collection("users").InsertOne(ctx, user)
			if insertErr != nil {
				c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_create_user")
				return
			}
		} else {
			c.Redirect(http.StatusTemporaryRedirect, "/login?error=database_query_error")
			return
		}
	} else {
		// อัปเดตข้อมูลล่าสุด
		updateFields := bson.M{}
		if user.Name != googleUser.Name && googleUser.Name != "" {
			user.Name = googleUser.Name
			updateFields["name"] = googleUser.Name
		}
		if user.Avatar != googleUser.Picture && googleUser.Picture != "" {
			user.Avatar = googleUser.Picture
			updateFields["avatar"] = googleUser.Picture
		}
		if len(updateFields) > 0 {
			_, _ = config.DB.Collection("users").UpdateOne(ctx, bson.M{"_id": user.ID}, bson.M{"$set": updateFields})
		}
	}

	// 4. ออก JWT Token ของระบบ
	token, err := middleware.GenerateToken(user)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/login?error=failed_to_generate_jwt")
		return
	}

	// 5. บันทึก Token ลง Cookie และ Redirect กลับหน้าบ้านหลักของ Vue app
	c.SetCookie("token", token, 86400, "/", "", false, true)
	c.Redirect(http.StatusTemporaryRedirect, "/")
}

// FirebaseLogin รับ ID Token จากหน้าบ้าน เพื่อทำการตรวจสอบสิทธิ์และดึงข้อมูลโปรไฟล์ผู้ใช้มาล็อกอินจริง
func (a *AuthController) FirebaseLogin(c *gin.Context) {
	var req struct {
		IDToken string `json:"id_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุ Firebase ID Token"})
		return
	}

	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ไม่ได้ตั้งค่าระบบ Firebase Project ID ในเซิร์ฟเวอร์หลังบ้าน (กรุณาระบุ FIREBASE_PROJECT_ID ใน .env)"})
		return
	}

	// 1. ตรวจสอบสิทธิ์ ID Token ด้วยฟังก์ชัน JWT
	claims, err := middleware.VerifyFirebaseIDToken(req.IDToken, projectID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("ID Token ของ Firebase ไม่ถูกต้อง หรือหมดอายุการใช้งาน: %v", err)})
		return
	}

	// 2. ตรวจสอบและดึงข้อมูล/สร้างบัญชีใน MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	err = config.DB.Collection("users").FindOne(ctx, bson.M{"email": claims.Email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// สร้างผู้ใช้ใหม่หากไม่พบในฐานข้อมูล
			user = models.User{
				ID:        primitive.NewObjectID(),
				Email:     claims.Email,
				Name:      claims.Name,
				Role:      "user",
				Avatar:    claims.Avatar,
				CreatedAt: time.Now(),
			}
			if user.Avatar == "" {
				user.Avatar = "https://images.unsplash.com/photo-1535713875002-d1d0cf377fde?q=80&w=150" // Default fallback
			}
			if user.Name == "" {
				user.Name = strings.Split(claims.Email, "@")[0]
			}
			_, insertErr := config.DB.Collection("users").InsertOne(ctx, user)
			if insertErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการสร้างบัญชีผู้ใช้ใหม่"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการตรวจสอบฐานข้อมูลผู้ใช้งาน"})
			return
		}
	} else {
		// อัปเดตข้อมูลผู้ใช้ล่าสุด
		updateFields := bson.M{}
		if user.Name != claims.Name && claims.Name != "" {
			user.Name = claims.Name
			updateFields["name"] = claims.Name
		}
		if user.Avatar != claims.Avatar && claims.Avatar != "" {
			user.Avatar = claims.Avatar
			updateFields["avatar"] = claims.Avatar
		}
		if len(updateFields) > 0 {
			_, _ = config.DB.Collection("users").UpdateOne(ctx, bson.M{"_id": user.ID}, bson.M{"$set": updateFields})
		}
	}

	// 3. ออก Token JWT ในเซสชันของเรา
	token, err := middleware.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการออกรหัส Token JWT ของระบบ"})
		return
	}

	// 4. บันทึก Cookie ลงในเว็บเบราว์เซอร์
	c.SetCookie("token", token, 86400, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "เข้าสู่ระบบผ่าน Firebase สำเร็จเสร็จสิ้น!",
		"user":    user,
	})
}
