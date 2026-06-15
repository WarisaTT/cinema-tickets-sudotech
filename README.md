# ระบบจองตั๋วภาพยนตร์แบบเรียลไทม์ (Cinema Ticket Booking System)

ระบบจองตั๋วภาพยนตร์ออนไลน์ที่พัฒนาขึ้นเพื่อแสดงความสามารถของ Full‑Stack Developer โดยเน้น:
- **ความปลอดภัย** (JWT, Role‑Based Access Control)
- **การจัดการ Concurrent Booking** ด้วย Distributed Lock (Redis + Lua Script) ป้องกัน Double Booking
- **การสื่อสารเรียลไทม์** ผ่าน WebSocket Hub
- **Event‑Driven Architecture** ด้วย Redis Pub‑Sub / MQ Worker
- **Audit Logging** แบบ Asynchronous ลง MongoDB

---

## 1. สถาปัตยกรรมระบบ (System Architecture)

```mermaid
flowchart TD
    subgraph Client [Frontend (Vue 3)]
        User[ผู้ใช้ – Browser]
    end

    subgraph BFF [Backend (Go Gin)]
        Gin[API Gateway]
        WSHub[WebSocket Hub]
        Worker[MQ Worker]
    end

    subgraph Data [Database & Cache]
        RedisLock[(Redis – Distributed Lock)]
        RedisPubSub[(Redis – Pub/Sub)]
        Mongo[(MongoDB – Audit & Booking)]
    end

    User -->|POST /api/bookings/lock| Gin
    Gin -->|Lua Script| RedisLock
    Gin -->|บันทึก Booking (locked)| Mongo
    Gin -->|Publish Event| RedisPubSub
    RedisPubSub -->|Subscribe| Worker
    Worker -->|Async Audit Log| Mongo
    Worker -->|Mock Notification| Console
    Worker -->|Broadcast Seat Map| WSHub
    WSHub -->|WebSocket Broadcast| User
```

---

## 2. เทคโนโลยี (Tech Stack)
- **Backend**: Go + Gin‑Gonic (Goroutine, Channels, WebSocket)
- **Frontend**: Vue 3 (Composition API) + Vite
- **Styling**: Vanilla CSS – ใช้ **Glassmorphism** + **Neon/Dark Mode** พร้อม micro‑animations
- **Database**: MongoDB (BSON driver)
- **Cache / Lock / MQ**: Redis (Lua scripts, Pub/Sub)
- **Auth**: JWT ที่ฝัง `role` (`admin` หรือ `user`)

---

## 3. ฟีเจอร์สำคัญ
### 3.1 การจองตั๋ว (Booking Flow)
1. ผู้ใช้เลือกที่นั่ง → `POST /api/bookings/lock`
2. Backend รัน Lua Script ตรวจสอบและสร้าง **Distributed Lock** (TTL 5 นาที) ใน Redis
3. สร้าง Booking เอกสารสถานะ `locked` ใน MongoDB
4. ส่ง Event `lock` ไปยัง Redis Pub/Sub
5. Worker ประมวลผล Event → บันทึก **Audit Log** (Async) และส่ง **Mock Notification**
6. Worker ส่งอัปเดตใหม่ผ่าน WebSocket ให้ผู้ใช้ทุกคนเห็นแบบเรียล‑ไทม์
7. ผู้ใช้ทำการชำระเงิน → `POST /api/bookings/{id}/payment` → สถานะเปลี่ยนเป็น `success` และลบ Lock
8. หากเกิน 5 นาที **Timeout** – Worker จะอัปเดตสถานะเป็น `timeout` ปล่อยที่นั่งให้คนอื่นจองได้

### 3.2 Role‑Based Access Control (RBAC)
- JWT มี claim `role`
- Middleware `AdminOnly` ตรวจสอบ claim ก่อนอนุญาตเข้าถึง API `/api/admin/*`
- Frontend แสดงเมนู **Admin Dashboard** และ **Audit Logs** เฉพาะผู้ใช้ที่มี `role: admin`

### 3.3 Audit Logging & Mock Notification
- ทุกเหตุการณ์สำคัญ (`Booking Success`, `Booking Timeout`, `Seat Released`, `System Error`) จะบันทึกเป็นเอกสาร `audit_logs` ใน MongoDB
- `mockNotificationSender` ใช้ **tagged switch** เพื่อแยกประเภทเหตุการณ์ (`success`, `timeout`)

---

## 4. การออกแบบ Lock (Redis Lock Strategy)
- **Atomic Multi‑Seat Lock**: ใช้ Lua Script ที่ทำงานแบบ single‑threaded บน Redis เพื่อเช็คและ `SET NX` คีย์หลายที่พร้อมกัน
- **Safe Release**: ปล่อย Lock เฉพาะเมื่อ `value` เป็น `user_id` ของผู้จอง เพื่อป้องกัน Race Condition

---

## 5. UI/UX การออกแบบ (Styling)
```css
.nav-logo {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-family: var(--font-display);
  font-size: 1.4rem;
  font-weight: 800;
  text-decoration: none;
  background: linear-gradient(135deg, #ffffff 0%, var(--text-muted) 100%);
  -webkit-background-clip: text;
  background-clip: text;      /* เพิ่มเพื่อความเข้ากันได้ */
  -webkit-text-fill-color: transparent;
}
```
- ใช้ `background-clip: text;` เพื่อให้ gradient ทำงานใน Chrome/Firefox อย่างสอดคล้อง
- ทุกปุ่มมี hover‑effects, transition micro‑animations เพื่อความรู้สึก **premium**

---

## 6. วิธีรันระบบ (Run Instructions)
```bash
# สตาร์ททั้งหมดด้วย Docker Compose
docker compose up --build
```
- Frontend: <http://localhost:3000>
- MongoDB: `mongodb://127.0.0.1:27017`
- Redis: `redis://127.0.0.1:6379`

### บัญชีทดสอบ
- `admin@cinema.com` – **admin**
- `john.doe@gmail.com` – **user**
- `jane@gmail.com` – **user**

---

## 7. สมมติฐาน & Trade‑offs
- ใช้ **Redis Pub/Sub** แทน Kafka/RabbitMQ เพื่อความ lightweight ในการสาธิต (ไม่มี persistence)
- Timeout ใช้ **Ticker** ตรวจสอบ MongoDB ทุก 5 วินาที แทน Keyspace Notifications ของ Redis เพื่อความแม่นยำและการ recover เมื่อเซิร์ฟเวอร์รีสตาร์ท

---

*เอกสารนี้อัพเดตล่าสุดเมื่อ 2026‑06‑15*
