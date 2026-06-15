package services

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// ตัวอัปเกรดความปลอดภัยและประเภทการสื่อสาร จาก HTTP GET ให้กลายเป็นโปรโตคอล WebSockets
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// อนุญาตการเชื่อมต่อจากทุก Domain ในโปรเจกต์ทดสอบ (เลี่ยงปัญหา Cross-Origin Resource Sharing)
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// WSEvent ข้อมูลสำหรับสื่อสารเหตุการณ์การอัปเดตเก้าอี้ไปยังหน้าบ้าน
type WSEvent struct {
	Type       string   `json:"type"`        // ประเภทอีเวนต์ เช่น "lock", "success", "timeout", "cancelled"
	ShowtimeID string   `json:"showtime_id"` // รอบฉายภาพยนตร์
	Seats      []string `json:"seats"`       // รายชื่อรหัสที่นั่ง เช่น ["E6", "E7"]
	UserID     string   `json:"user_id"`     // ผู้ใช้ที่เป็นต้นเหตุการจอง
}

// Client ตัวแทนการเชื่อมต่อของเว็บเบราว์เซอร์หนึ่งหน้าจอที่สแตนด์บายเปิดใช้งานอยู่
type Client struct {
	ShowtimeID string          // รอบฉายที่เบราว์เซอร์นี้กำลังจ้องดูอยู่
	Conn       *websocket.Conn // อ็อบเจกต์เชื่อมต่ออินสแตนซ์ของ WebSocket
	Send       chan []byte     // แนลแนลส่งข้อความจากระบบส่งออกไปยังคิวเขียนลงซ็อกเก็ต
}

// WSHub ศูนย์กลางหลักที่ควบคุมการกระจายข้อมูลและการเข้าออกของ Client ทั้งหมด
type WSHub struct {
	// Clients เก็บห้องของรอบฉายภาพยนตร์ และ Client ทั้งหมดที่เปิดเข้ามาดู
	Clients map[string]map[*Client]bool
	// Broadcast แนลแนลสำหรับส่งกระจายข่าวสารจากระบบไปยังลูกค้าในรอบฉายที่ตรงกัน
	Broadcast chan WSEvent
	// Register สำหรับส่ง Client ที่เข้ามาเชื่อมต่อใหม่เข้าสู่ Hub
	Register chan *Client
	// Unregister สำหรับถอดการเชื่อมต่อและเคลียร์ความทรงจำที่ใช้กับ Client ที่หลุดไป
	Unregister chan *Client
	// mutex คอยล็อกสิทธิ์ในการจัดแจงข้อมูลเพื่อป้องกันข้อผิดพลาดเวลาที่มีผู้ใช้เข้าและออกพร้อมๆ กัน (Race Condition)
	mutex sync.RWMutex
}

// GlobalWSHub ตัวแปรแชร์กึ่งกลางเพื่อให้นักเขียนโค้ดตัวอื่นๆ เรียกใช้ WSHub ได้จากทั่วระบบ
var GlobalWSHub *WSHub

// InitWSHub ฟังก์ชันสตาร์ทระบบบริหารจัดการ WebSocket
func InitWSHub() {
	GlobalWSHub = &WSHub{
		Clients:    make(map[string]map[*Client]bool),
		Broadcast:  make(chan WSEvent),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
	// เรียกให้ฟังก์ชัน Run ทำงานเบื้องหลังแยกเป็นอีกด้ายทำงาน (Goroutine)
	go GlobalWSHub.Run()
}

// Run บูตลูปหลักคอยฟังสัญญาณอัปเดตจากช่องทาง Channels แบบตลอดเวลา
// Run starts the hub's main event loop that runs forever handling client registration, unregistration, and broadcasts.
func (h *WSHub) Run() {
	for {
		select {
		// กรณีที่มีลูกค้าใหม่เชื่อมต่อเข้ามา
		case client := <-h.Register:
			h.mutex.Lock()
			// หากห้องของรอบฉายนี้ยังว่างอยู่ ให้ริเริ่มสร้างห้องขึ้นมาในหน่วยความจำ
			if _, exists := h.Clients[client.ShowtimeID]; !exists {
				h.Clients[client.ShowtimeID] = make(map[*Client]bool)
			}
			h.Clients[client.ShowtimeID][client] = true
			h.mutex.Unlock()
			log.Printf("ผู้ใช้เชื่อมต่อ WebSocket ในรอบฉาย %s (จำนวนผู้ชมในห้อง: %d)", client.ShowtimeID, len(h.Clients[client.ShowtimeID]))

		// กรณีที่ลูกค้าปิดการเชื่อมต่อ หรือเครื่องหลุด
		case client := <-h.Unregister:
			h.mutex.Lock()
			if clientsInRoom, exists := h.Clients[client.ShowtimeID]; exists {
				if _, ok := clientsInRoom[client]; ok {
					// ลบข้อมูลออกและทำการปิดท่อเขียนข้อมูล
					delete(clientsInRoom, client)
					close(client.Send)
					log.Printf("ผู้ใช้ออกจาก WebSocket ในรอบฉาย %s", client.ShowtimeID)
				}
				// เคลียร์คีย์ห้องจองทิ้งถ้าในห้องรอบฉายนี้ไม่เหลือคนดูอยู่เลย เพื่อไม่ให้แรมรั่วซึม
				if len(clientsInRoom) == 0 {
					delete(h.Clients, client.ShowtimeID)
				}
			}
			h.mutex.Unlock()

		// กรณีที่มีข้อมูลอัปเดตเก้าอี้ส่งเข้ามารอการกระจาย
		case event := <-h.Broadcast:
			h.mutex.RLock()
			clientsInRoom, exists := h.Clients[event.ShowtimeID]
			if exists {
				// แปลง WSEvent ให้เป็นก้อน JSON ไบต์ครั้งเดียว เพื่อลดความสิ้นเปลืองซีพียูในการแปลงหลายๆ หน
				eventBytes, err := json.Marshal(event)
				if err != nil {
					log.Printf("แปลง JSON อีเวนต์ WebSocket ผิดพลาด: %v", err)
					h.mutex.RUnlock()
					continue
				}

				// ลูปจัดส่งข้อมูล JSON ให้ลูกค้าทุกคนในห้องรอบฉายเดียวกันได้รับทราบ
				for client := range clientsInRoom {
					select {
					// ส่งก้อนไบต์เข้าช่อง Send ประจำตัวของลูกค้า
					case client.Send <- eventBytes:
					default:
						// หากช่องทางส่งช้าหรือเต็ม แสดงว่าเครื่องลูกค้าช้ามาก ให้ทำการเคลียร์ทิ้งป้องกันระบบส่วนกลางช้า
						close(client.Send)
						h.mutex.Lock()
						delete(clientsInRoom, client)
						h.mutex.Unlock()
					}
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// readPump คอยอ่านสถานะเครือข่ายของฝั่งผู้ใช้อยู่ตลอดเวลา เพื่อรับรู้เมื่อลูกค้าตัดการเชื่อมต่อ
// readPump continuously reads messages from the WebSocket to detect disconnects; runs forever until an error occurs.
func (c *Client) readPump() {
	defer func() {
		// แจ้งให้ Hub ทราบเพื่อนำ Client ตัวนี้ออกจากระบบบริหารจัดการและปิดการเชื่อมต่อลง
		GlobalWSHub.Unregister <- c
		c.Conn.Close()
	}()

	// วนลูปอ่านข้อมูลขยะที่ส่งมาจากหน้าเบราว์เซอร์ (เพื่อตรวจจับการ Disconnect ของเว็บเบราว์เซอร์ปลายทาง)
	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			// หากเกิดข้อผิดพลาดในการอ่าน หรือลูกค้าปิดแท็บเว็บเบราว์เซอร์ไป ลูปจะหลุดออกทันที
			break
		}
	}
}

// writePump continuously sends queued messages to the client; runs forever until the Send channel is closed.
// writePump ดึงข้อมูลจากคิว Send ของ Client แล้วทำการยิงข้อมูลผ่านเน็ตเวิร์กไปยังหน้าบ้านจริง
func (c *Client) writePump() {
	defer func() {
		c.Conn.Close()
	}()

	// writePump continuously reads messages from the Send channel until it is closed
	for message := range c.Send {
		// Write each message as a TextMessage to the client
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			// If write fails, close the connection and exit
			c.Conn.Close()
			return
		}
	}
	// Channel closed, cleanup handled by defer
}

// ServeWS จัดเตรียมพอร์ตและตอบรับการยกระดับโปรโตคอลเมื่อลูกค้าเชื่อมต่อ WebSocket เข้ามา
func ServeWS(w http.ResponseWriter, r *http.Request, showtimeID string) {
	// อัปเกรดการสื่อสารให้กลายเป็น WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("เกิดข้อผิดพลาดในการอัปเกรด WebSocket: %v", err)
		return
	}

	// สร้างตัวแปร Client ใหม่ประจำแท็บเชื่อมต่อนี้
	client := &Client{
		ShowtimeID: showtimeID,
		Conn:       conn,
		Send:       make(chan []byte, 256), // ขนาดบัฟเฟอร์คิวสำหรับการสำรองส่งออก
	}

	// ส่งลูกค้ารายนี้เข้าไปบันทึกไว้ใน Hub
	GlobalWSHub.Register <- client

	// สตาร์ท Goroutines ย่อยแยกการอ่านและเขียนข้อมูลเพื่อประสิทธิภาพการทำงานแบบ Concurrency
	go client.writePump()
	go client.readPump()
}

// BroadcastEvent ส่งก้อนเหตุการณ์ WSEvent เข้าสู่ช่องทาง Broadcast ของ Hub เพื่อกระจายข้อมูลให้ลูกค้าในห้อง
func (h *WSHub) BroadcastEvent(event WSEvent) {
	h.Broadcast <- event
}

