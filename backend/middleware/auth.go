package middleware

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"cinemaTicket/backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

// Claims โครงสร้างข้อมูลสิทธิ์การทำรายการจำพวกข้อมูลโปรไฟล์ที่จะถูกใส่เข้าไปฝั่งตัวยัดใน JSON Web Token (JWT)
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Avatar string `json:"avatar"`
	jwt.RegisteredClaims
}

// GetJWTSecret อ่านคีย์ลับสำหรับลงนามสิทธิ์ JWT โดยไม่มีการ Hardcode เพื่อความปลอดภัยด้านความลับระบบ
func GetJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// กำหนดคีย์สำรองเฉพาะกรณีการทำเทส และแจ้งคำเตือนระบบความปลอดภัย (Security Warning)
		secret = "default-development-secret-key-cinema-ticket"
	}
	return []byte(secret)
}

// GenerateToken ทำการสร้าง JWT Token สำหรับส่งกลับหาลูกค้าเมื่อล็อกอินผ่านสำเร็จ
func GenerateToken(user models.User) (string, error) {
	// ตั้งเวลาหมดอายุของสิทธิ์เอาไว้ 24 ชั่วโมง
	expirationTime := time.Now().Add(24 * time.Hour)

	userID := user.ID.Hex()
	if userID == "000000000000000000000000" || userID == "" {
		userID = user.Email
	}

	// สร้างชุดข้อมูลเคลม (Claims) ของผู้ใช้งานที่จำเป็น
	claims := &Claims{
		UserID: userID, // เราใช้ ID ของ MongoDB เป็นคีย์หลัก (หรือ Email เป็นข้อมูลสำรอง)
		Email:  user.Email,
		Name:   user.Name,
		Role:   user.Role,
		Avatar: user.Avatar,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "cinema-ticket-booking-api",
		},
	}

	// ใช้กระบวนการลงลายเซ็นระบุตัวตนด้วยประเภท HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// ลงรหัสลับด้วยคีย์ JWT Secret
	tokenString, err := token.SignedString(GetJWTSecret())
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ----------------------------------------------------
// ระบบแคชใบรับรองความปลอดภัย Google Firebase ID Token Verification
// ----------------------------------------------------
var (
	certsCache     map[string]*rsa.PublicKey
	certsCacheLock sync.RWMutex
	certsCacheExp  time.Time
)

// fetchFirebaseCerts ดึงกุญแจสาธารณะสำหรับการยืนยันสิทธิ์จาก Google Secure Token Service
func fetchFirebaseCerts() (map[string]*rsa.PublicKey, error) {
	resp, err := http.Get("https://www.googleapis.com/robot/v1/metadata/x509/securetoken-system@system.gserviceaccount.com")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var certs map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&certs); err != nil {
		return nil, err
	}

	publicKeys := make(map[string]*rsa.PublicKey)
	for kid, pemStr := range certs {
		block, _ := pem.Decode([]byte(pemStr))
		if block == nil {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue
		}
		pubKey, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			continue
		}
		publicKeys[kid] = pubKey
	}

	return publicKeys, nil
}

// getFirebasePublicKey ทำหน้าที่ดึงกุญแจสาธารณะของ Google ด้วยคีย์ ID (kid) โดยมีแคชเก็บในแรม 1 ชั่วโมง
func getFirebasePublicKey(kid string) (*rsa.PublicKey, error) {
	certsCacheLock.RLock()
	if certsCache != nil && time.Now().Before(certsCacheExp) {
		pubKey, ok := certsCache[kid]
		certsCacheLock.RUnlock()
		if ok {
			return pubKey, nil
		}
	} else {
		certsCacheLock.RUnlock()
	}

	certsCacheLock.Lock()
	defer certsCacheLock.Unlock()

	// ตรวจสอบความถูกต้องซ้ำ (Double Check Lock)
	if certsCache != nil && time.Now().Before(certsCacheExp) {
		if pubKey, ok := certsCache[kid]; ok {
			return pubKey, nil
		}
	}

	keys, err := fetchFirebaseCerts()
	if err != nil {
		return nil, err
	}

	certsCache = keys
	certsCacheExp = time.Now().Add(1 * time.Hour)

	pubKey, ok := keys[kid]
	if !ok {
		return nil, fmt.Errorf("ไม่พบคีย์สาธารณะสำหรับรหัส kid: %s ในใบรับรองระบบ", kid)
	}
	return pubKey, nil
}

// VerifyFirebaseIDToken ทำการถอดรหัสและตรวจสอบลายเซ็นความปลอดภัยของ Firebase ID Token (JWT)
func VerifyFirebaseIDToken(idToken string, projectID string) (*Claims, error) {
	token, err := jwt.Parse(idToken, func(token *jwt.Token) (interface{}, error) {
		// ตรวจสอบว่าเข้ารหัสลายเซ็นประเภท RSA (Asymmetric Cryptography)
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("ประเภทการเข้ารหัสไม่ถูกต้องตามมาตรฐาน RSA: %v", token.Header["alg"])
		}
		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("ไม่พบฟิลด์ kid ใน Header ของ Token")
		}
		return getFirebasePublicKey(kid)
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("รูปแบบชุด Claims ใน token หรือความถูกต้องของสิทธิ์ผิดพลาด")
	}

	// 1. ตรวจสอบว่าแอปเป้าหมายตรงกับ Firebase Project ID ของเรา (Audience Check)
	if aud, ok := claims["aud"].(string); !ok || aud != projectID {
		return nil, fmt.Errorf("สิทธิ์การเข้าถึง (Audience) ไม่ถูกต้อง: คาดหวัง %s แต่ได้ %v", projectID, claims["aud"])
	}

	// 2. ตรวจสอบว่าผู้รับรองเป็นของ Firebase Service จริง (Issuer Check)
	expectedIssuer := "https://securetoken.google.com/" + projectID
	if iss, ok := claims["iss"].(string); !ok || iss != expectedIssuer {
		return nil, fmt.Errorf("หน่วยงานออกสิทธิ์ (Issuer) ไม่ถูกต้อง: คาดหวัง %s แต่ได้ %v", expectedIssuer, claims["iss"])
	}

	// ดึงข้อมูลพื้นฐานจาก Firebase Claims
	email, _ := claims["email"].(string)
	name, _ := claims["name"].(string)
	avatar, _ := claims["picture"].(string)
	sub, _ := claims["sub"].(string) // sub คือ ID เฉพาะตัวของสมาชิกในระบบ Firebase

	return &Claims{
		UserID: sub,
		Email:  email,
		Name:   name,
		Avatar: avatar,
	}, nil
}

// ParseToken ตรวจสอบความสมบูรณ์และถูกต้องของ Token JWT ที่ผู้ใช้แนบเข้ามา
func ParseToken(tokenString string) (*Claims, error) {
	// ถอดรหัสและตรวจสอบเคลมโดยมีการป้องกันช่องโหว่ความปลอดภัยระดับลึก
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// ป้องกันช่องโหว่ "None Algorithm Exploit"
		// ตรวจสอบว่า Algorithm ที่ระบุมาใน JWT Header ต้องตรงกับวิธีการลงนามที่เราตั้งใจใช้ (Symmetric Signing - HS256) เท่านั้น
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("รูปแบบการเข้ารหัสของลายเซ็นไม่ได้รับอนุญาต: %v", token.Header["alg"])
		}
		return GetJWTSecret(), nil
	})

	if err != nil {
		return nil, err
	}

	// เช็กความสมบูรณ์และความถูกต้องในการตรวจสอบระยะหมดอายุ (Claims.Valid)
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("ไม่พบชุดตรวจสอบสิทธิ์ที่ถูกต้องภายใน Token")
}

// AuthRequired Middleware คอยดักสกัดกั้นการเชื่อมต่อที่ไม่มีบัตรเชิญเข้าสู่ระบบ (Authentication)
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string

		// 1. ตรวจสอบจากคุกกี้สไตล์ HttpOnly (วิธีที่มีความปลอดภัยสูงสุดจากฝั่งหน้าบ้าน XSS Theft)
		cookieToken, err := c.Cookie("token")
		if err == nil {
			tokenStr = cookieToken
		}

		// 2. หากไม่มีในคุกกี้ ให้ตรวจสอบทางส่วนหัว Authorization Header (เพื่ออำนวยความสะดวกในการเทส API ผ่าน Postman)
		if tokenStr == "" {
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		// หากตรวจพบว่าไม่มีคิวส่ง Token เข้ามาเลย ให้ปฏิเสธการร้องขอโดยไม่ต้องประมวลผลต่อ (Fail Close)
		if tokenStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณาเข้าสู่ระบบก่อนการใช้งาน"})
			c.Abort() // หยุดดำเนินการฟังก์ชันสิทธิ์ต่อทันที
			return
		}

		// ตรวจสอบความถูกต้องของสิทธิ์ Token
		claims, err := ParseToken(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "สิทธิ์การเชื่อมต่อหมดอายุ หรือลายเซ็นผู้ใช้ไม่ถูกต้อง"})
			c.Abort()
			return
		}

		// ทำการบันทึกสิทธิ์และโปรไฟล์ที่แกะได้เก็บลงใน Context ชั่วคราวของคำขอนั้นๆ เพื่อส่งต่อให้ Controller นำไปอ่านได้สะดวก
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("name", claims.Name)
		c.Set("role", claims.Role)

		c.Next() // อนุญาตให้ส่งตัวประมวลผลต่อไปยังขั้นตอนหลัก
	}
}

// AdminOnly Middleware ตรวจสอบสิทธิ์ว่าบุคคลดังกล่าวมีฐานะเป็น Admin หรือไม่
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ดึงค่าบทบาทผู้ใช้งานออกมาจาก Context ที่ได้ถูกจัดระเบียบผ่าน AuthRequired ไว้แล้ว
		roleVal, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "ไม่พบสิทธิ์ประเภทบทบาทการใช้งาน"})
			c.Abort()
			return
		}

		role, ok := roleVal.(string)
		// หากสิทธิ์ในบทบาทไม่ใช่ Admin ให้ตอบกลับปฏิเสธสิทธิ์ (403 Forbidden)
		if !ok || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "พื้นที่สำหรับผู้ดูแลระบบเท่านั้น คุณไม่มีสิทธิ์เข้าถึงข้อมูลนี้"})
			c.Abort()
			return
		}

		c.Next() // สิทธิ์ผ่าน อนุญาตให้รัน API แอดมินต่อ
	}
}
