# ==========================================
# ขั้นที่ 1: ติดตั้ง Node.js และคอมไพล์ซอร์สโค้ด Vue 3 (Build Stage)
# ==========================================
FROM node:18-alpine AS builder

WORKDIR /app

# คัดลอกไฟล์ตรวจสอบแพ็กเกจไลบรารี
COPY package*.json ./

# สั่งดาวน์โหลดไลบรารีทั้งหมดในคราวเดียว
RUN npm install

# คัดลอกซอร์สโค้ด Vue 3 ทั้งหมดของหน้าบ้าน
COPY . .

# คอมไพล์โปรเจกต์ให้กลายเป็นไฟล์ Static (HTML, CSS, JS) เก็บไว้ที่ไดเรกทอรี /dist
RUN npm run build

# ==========================================
# ขั้นที่ 2: รันไฟล์เบาด้วยเว็บเซิร์ฟเวอร์ Nginx (Run Stage)
# ==========================================
FROM nginx:1.25-alpine

# ลบไฟล์การตั้งค่าดั้งเดิมของ Nginx ออกก่อน
RUN rm /etc/nginx/conf.d/default.conf

# คัดลอกไฟล์ตั้งค่า Nginx (Reverse Proxy) ของเราไปทับแทนที่
COPY nginx.conf /etc/nginx/conf.d/

# คัดลอกไฟล์ Static ที่คอมไพล์เสร็จสิ้นจากขั้นแรก ไปวางที่หน้าเว็บสำหรับใช้งานบริการของ Nginx
COPY --from=builder /app/dist /usr/share/nginx/html

# แจ้งว่าบริการนี้ทำงานที่พอร์ต 80
EXPOSE 80

# สั่งให้ Nginx รันแบบเบื้องหน้า (Foreground) เพื่อให้คอนเทนเนอร์ไม่หลุดหยุดทำงาน
CMD ["nginx", "-g", "daemon off;"]
