# ==========================================
# ขั้นที่ 1: ขั้นตอนการคอมไพล์โค้ด Go (Build Stage)
# ==========================================
FROM golang:1.20-alpine AS builder

# ติดตั้งโปรแกรม git และ ca-certificates เผื่อกรณีใช้ดึงข้อมูลโมดูลภายนอก
RUN apk add --no-cache git ca-certificates

# กำหนดโฟลเดอร์ทำงานภายในคอนเทนเนอร์
WORKDIR /app

# คัดลอกไฟล์จัดการ Dependencies ของโปรเจกต์ Go
COPY go.mod go.sum ./

# ทำการดาวน์โหลดโมดูลต่าง ๆ มารอไว้ใน Cache ของ Docker
RUN go mod download

# คัดลอกซอร์สโค้ด Go ทั้งหมดของหลังบ้าน
COPY . .

# สั่งคอมไพล์โค้ดให้กลายเป็นไฟล์ไบนารีชื่อ 'server'
# โดยปิดการทำงานของ CGO (C Go) เพื่อให้ไฟล์ไบนารีทำงานได้อย่างอิสระไม่ผูกกับไลบรารีของ OS (Static Link)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server main.go

# ==========================================
# ขั้นที่ 2: ขั้นตอนการติดตั้งตัวรันจริงแบบเบาหวิว (Run Stage)
# ==========================================
FROM alpine:3.18

# อัปเดต CA Certificates เพื่อให้สามารถยิง HTTPS ไปด้านนอกได้ปลอดภัย (เช่น Google OAuth)
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# คัดลอกไฟล์ไบนารี 'server' จากขั้นแรกมาที่ไดเรกทอรีทำงาน
COPY --from=builder /app/server .
# คัดลอกไฟล์ตั้งค่า .env มาด้วยเพื่อให้ระบบทำงานได้ตามค่าที่เปลี่ยน
COPY --from=builder /app/.env .

# ประกาศว่าแอปพลิเคชันนี้จะทำงานและสื่อสารที่พอร์ต 8080
EXPOSE 8080

# คำสั่งเริ่มต้นรันเซิร์ฟเวอร์หลังบ้านเมื่อบูตคอนเทนเนอร์
ENTRYPOINT ["./server"]
