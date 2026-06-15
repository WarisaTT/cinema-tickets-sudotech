<template>
  <div class="seat-map-wrapper">
    <!-- ปุ่มย้อนกลับ -->
    <div style="margin-bottom: 1.5rem; max-width: 1400px; margin: 0 auto; padding: 0 2rem;">
      <button class="btn-secondary" style="width: auto; padding: 0.5rem 1rem;" @click="goBack">
        ← ย้อนกลับ
      </button>
    </div>

    <!-- คอนเทนเนอร์แสดงผลหลัก แบ่งครึ่ง ผังเก้าอี้ซ้าย - รายละเอียดขวา -->
    <div class="seat-map-container">
      
      <!-- ฝั่งผังเก้าอี้และหน้าจอ (Left Panel) -->
      <div class="seat-grid-card glass-panel">
        
        <!-- หน้าจอโปรเจกชันโค้งฉายแสง -->
        <div class="cinema-screen-container">
          <div class="cinema-screen-arc"></div>
          <div class="cinema-screen-label">จอภาพยนตร์ (SCREEN)</div>
        </div>

        <!-- รายละเอียดภาพยนตร์และรอบฉายหัวผัง -->
        <div v-if="showtime" style="text-align: center; margin-bottom: 2rem;">
          <h3 style="font-size: 1.2rem; font-weight: 700; color: var(--color-primary);">{{ movieTitle }}</h3>
          <p style="font-size: 0.85rem; color: var(--text-muted); margin-top: 0.25rem;">
            {{ formatThaiDate(showtime.date) }} | เวลา {{ showtime.time }} | {{ showtime.screen }}
          </p>
        </div>

        <!-- ผังที่นั่งโรงภาพยนตร์แบบเรียลไทม์ (120 ที่นั่ง แถว A-J คอลัมน์ 1-12) -->
        <div class="seats-grid">
          <div v-for="row in rows" :key="row" class="seats-row">
            <!-- แสดงป้ายแถวทางซ้าย เช่น A, B... -->
            <span class="row-label">{{ row }}</span>
            
            <!-- วนลูปวาดกล่องเก้าอี้ 1-12 ในแต่ละแถว -->
            <div 
              v-for="col in 12" 
              :key="col" 
              class="seat-box" 
              :class="getSeatClass(row, col)"
              @click="handleSeatClick(row, col)"
            >
              {{ row }}{{ col }}
            </div>

            <!-- แสดงป้ายแถวทางขวา -->
            <span class="row-label">{{ row }}</span>
          </div>
        </div>

        <!-- แถบคำอธิบายสัญลักษณ์สีที่นั่ง -->
        <div class="seats-legend">
          <div class="legend-item">
            <div class="legend-color" style="background: rgba(16, 185, 129, 0.15); border-color: var(--color-seat-available);"></div>
            <span>ว่าง (Available)</span>
          </div>
          <div class="legend-item">
            <div class="legend-color" style="background: var(--color-accent); border-color: var(--color-accent);"></div>
            <span>เลือกอยู่ (Selected)</span>
          </div>
          <div class="legend-item">
            <div class="legend-color" style="background: rgba(168, 85, 247, 0.12); border-color: var(--color-seat-locked);"></div>
            <span>ถูกล็อก (Locked 5:00)</span>
          </div>
          <div class="legend-item">
            <div class="legend-color" style="background: rgba(239, 68, 68, 0.15); border-color: var(--color-seat-booked);"></div>
            <span>จองแล้ว (Booked)</span>
          </div>
        </div>
      </div>

      <!-- ฝั่งการทำธุรกรรมสรุปข้อมูล (Right Sidebar Panel) -->
      <div class="booking-summary-sidebar glass-panel">
        <h2 style="font-size: 1.4rem; border-bottom: 1px solid rgba(255,255,255,0.05); padding-bottom: 0.75rem;">
          สรุปรายการจอง
        </h2>

        <!-- กล่องนับเวลาถอยหลังสีแดงเตือนใจความปลอดภัยเมื่อที่นั่งถูกล็อกสำเร็จ -->
        <div v-if="isLockedState && countdownSeconds > 0" class="timer-box-red">
          <div class="timer-title">ที่นั่งของคุณถูกล็อกชั่วคราว!</div>
          <div class="timer-countdown">{{ formatTime(countdownSeconds) }}</div>
          <div style="font-size: 0.75rem; color: rgba(255,255,255,0.7); margin-top: 0.25rem;">
            กรุณาชำระเงินให้ทันเวลาก่อนที่นั่งหลุดล็อก
          </div>
        </div>

        <!-- รายละเอียดภาพยนตร์และตำแหน่งที่นั่งที่เลือก -->
        <div class="summary-details">
          <div class="summary-row">
            <span class="summary-label">ภาพยนตร์</span>
          </div>
          <div class="summary-movie-title">{{ movieTitle }}</div>
          
          <div class="summary-row" style="margin-top: 0.5rem;">
            <span class="summary-label">โรงฉาย / รอบฉาย</span>
            <span v-if="showtime" class="summary-value">{{ showtime.screen }} ({{ showtime.time }})</span>
          </div>

          <div class="summary-row">
            <span class="summary-label">ที่นั่งที่เลือก</span>
            <!-- แสดงรายชื่อที่นั่งที่ผู้ใช้เลือกในปัจจุบัน -->
            <div class="summary-seats-pills">
              <span v-if="allSelectedSeats.length === 0" style="color: var(--text-muted); font-size: 0.9rem;">
                ยังไม่ได้เลือกที่นั่ง
              </span>
              <span v-for="seat in allSelectedSeats" :key="seat" class="seat-pill" :class="{ locked: isLockedState }">
                {{ seat }}
              </span>
            </div>
          </div>
        </div>

        <!-- สรุปราคาสุทธิใบจอง -->
        <div class="summary-total">
          <span class="summary-label" style="font-size: 1.05rem;">ยอดชำระเงินสุทธิ:</span>
          <span class="total-price">฿{{ totalAmount }}</span>
        </div>

        <!-- ปุ่มดำเนินการหลัก (จะปรับเปลี่ยนข้อความและ Logic ตามสถานะล็อก) -->
        <div style="margin-top: 1rem;">
          <!-- 1. โหมดจ่ายเงินเมื่อระบบล็อกเสร็จสิ้น -->
          <button 
            v-if="isLockedState" 
            class="btn-primary" 
            @click="proceedToPayment"
          >
            ชำระเงินค่าตั๋ว
          </button>
          
          <!-- 2. โหมดการล็อกเก้าอี้ก่อนการชำระเงิน -->
          <button 
            v-else 
            class="btn-primary" 
            :disabled="localSelectedSeats.length === 0" 
            @click="lockSelectedSeats"
          >
            ล็อกที่นั่งเพื่อดำเนินการต่อ
          </button>
          
          <!-- ปุ่มยกเลิก/คืนที่นั่ง -->
          <button 
            v-if="isLockedState" 
            class="btn-link-cancel" 
            @click="cancelBooking"
          >
            ยกเลิกและปล่อยที่นั่งคืน
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router'
import { globalState } from '../main.js'

export default {
  name: 'SeatMapView',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const showtimeID = route.params.id

    const showtime = ref(null)
    const movieTitle = ref('กำลังโหลดข้อมูล...')
    
    // ผังเก็บสถานะเก้าอี้ทั้งหมด (A1 -> available / locked / booked)
    const seatsState = ref({})
    // แผนที่เจ้าของล็อกเก้าอี้ (A1 -> user_id)
    const seatsOwners = ref({})

    // ลิสต์เก้าอี้ที่ผู้ใช้คลิกเลือกก่อนกดส่งล็อก (ก่อนกด API Lock)
    const localSelectedSeats = ref([])
    // ตัวบันทึกคีย์ Booking ID เมื่อหลังบ้านล็อกและเซฟสำเร็จ
    const bookingID = ref('')

    // ควบคุมสถานะและเวลานับถอยหลังในการโอนชำระเงิน
    const isLockedState = ref(false)
    const countdownSeconds = ref(0)
    let countdownInterval = null

    // จัดเตรียมข้อมูลแถวผังที่นั่งของโรงหนัง
    const rows = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J']

    // เก็บอินสแตนซ์ซ็อกเก็ต WebSocket
    let ws = null

    // คำนวณรายชื่อที่นั่งทั้งหมดที่ต้องโชว์ในแท็บสรุป (รวมเก้าอี้ที่กดเลือก และเก้าอี้ที่ล็อกสำเร็จแล้ว)
    const allSelectedSeats = computed(() => {
      return localSelectedSeats.value
    })

    // คำนวณค่าราคารวม
    const totalAmount = computed(() => {
      if (!showtime.value) return 0
      return allSelectedSeats.value.length * showtime.value.price
    })

    // โหลดรายละเอียดรอบฉายและผังที่นั่งตั้งต้น
    onMounted(async () => {
      await fetchShowtimeDetails()
      connectWebSocket()
      await checkActiveLockedBooking()
    })

    // เคลียร์ Interval และปิดการเชื่อมต่อ Websocket ทุกครั่งเมื่อผู้ใช้เปลี่ยนออกไปหน้าอื่น (ป้องกันแรมรั่ว)
    onUnmounted(() => {
      clearInterval(countdownInterval)
      if (ws) {
        ws.close()
      }
    })

    // ค้นหารายการล็อกที่นั่งเดิมที่ยังไม่หมดเวลาสำหรับรอบฉายนี้ (เมื่อกดลิงก์ชำระเงินเข้ามาใหม่)
    const checkActiveLockedBooking = async () => {
      try {
        const res = await fetch('/api/bookings')
        if (res.ok) {
          const bookingsList = await res.json()
          if (bookingsList && Array.isArray(bookingsList)) {
            const activeBooking = bookingsList.find(
              b => b.showtime_id === showtimeID && b.status === 'locked'
            )
            if (activeBooking) {
              const lockedTime = new Date(activeBooking.locked_at).getTime()
              const elapsed = Math.floor((Date.now() - lockedTime) / 1000)
              const remaining = 300 - elapsed
              
              if (remaining > 0) {
                bookingID.value = activeBooking.id
                localSelectedSeats.value = activeBooking.seats
                isLockedState.value = true
                countdownSeconds.value = remaining
                startTimer()
              }
            }
          }
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการตรวจสอบรายการล็อกเดิม: ", e)
      }
    }

    // โหลดประวัติผังที่นั่งจากเซิร์ฟเวอร์
    const fetchShowtimeDetails = async () => {
      try {
        const res = await fetch(`/api/showtimes/${showtimeID}`)
        if (res.ok) {
          const data = await res.json()
          showtime.value = data.showtime
          seatsState.value = data.seats
          seatsOwners.value = data.owners
          
          // โหลดชื่อหนังไทย
          await fetchMovieTitle(data.showtime.movie_id)
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการดึงข้อมูลผังที่นั่ง: ", e)
      }
    }

    // โหลดชื่อภาพยนตร์เรื่องดังกล่าว
    const fetchMovieTitle = async (movieID) => {
      try {
        const res = await fetch('/api/movies')
        if (res.ok) {
          const movies = await res.json()
          const matched = movies.find(m => m.id === movieID)
          if (matched) {
            movieTitle.value = matched.title
          }
        }
      } catch (e) {
        movieTitle.value = "ไม่พบภาพยนตร์"
      }
    }

    // สตาร์ทการเชื่อมต่อและดักจับเหตุการณ์แบบเรียลไทม์ (WebSockets Flow)
    const connectWebSocket = () => {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//${window.location.host}/ws/showtimes/${showtimeID}`
      
      logWebSocketConnection(wsUrl)
      
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        console.log("WebSocket เชื่อมต่อสำเร็จ! กำลังซิงค์ข้อมูลรอบฉายล่าสุด...")
        fetchShowtimeDetails()
      }

      ws.onmessage = (event) => {
        const ev = JSON.parse(event.data)
        
        // ----------------------------------------------------
        // รับและคัดสรรข่าวอัปเดตเก้าอี้เรียลไทม์จากระบบเซิร์ฟเวอร์
        // ----------------------------------------------------
        
        // กรณีที่นั่งโดนผู้อื่นสั่งล็อก (lock) หรือจองสำเร็จ (success) หรือปลดล็อก (timeout/cancelled)
        if (ev.showtime_id === showtimeID) {
          ev.seats.forEach(seat => {
            if (ev.type === 'lock') {
              seatsState.value[seat] = 'locked'
              seatsOwners.value[seat] = ev.user_id
              // ถ้าคนอื่นล็อกที่นั่งนี้ ให้เอาที่นั่งนี้ออกจากคิวเลือกปัจจุบัน
              if (ev.user_id !== globalState.user.email && ev.user_id !== globalState.user.id) {
                localSelectedSeats.value = localSelectedSeats.value.filter(s => s !== seat)
              }
            } else if (ev.type === 'success') {
              seatsState.value[seat] = 'booked'
              seatsOwners.value[seat] = ev.user_id
              // ถ้าคนอื่นจองที่นั่งนี้สำเร็จ ให้เอาออกจากคิวเลือกปัจจุบัน
              if (ev.user_id !== globalState.user.email && ev.user_id !== globalState.user.id) {
                localSelectedSeats.value = localSelectedSeats.value.filter(s => s !== seat)
              }
            } else if (ev.type === 'timeout' || ev.type === 'cancelled' || ev.type === 'seat_released') {
              seatsState.value[seat] = 'available'
              delete seatsOwners.value[seat]
              
              // หากเก้าอี้ที่โดนเคลียร์เป็นเก้าอี้ที่ผู้ใช้นี้กำลังล็อกจองอยู่ (หมายถึงหมดเวลาชำระเงิน)
              // ให้ทำการดีดตัวส่งไปที่หน้าหมดเวลา
              if (ev.type === 'timeout' && (ev.user_id === globalState.user.email || ev.user_id === globalState.user.id)) {
                handleLocalTimeout()
              }
            }
          })
        }
      }

      ws.onerror = (err) => {
        console.error("เกิดข้อผิดพลาดในการสื่อสาร WebSocket: ", err)
      }

      ws.onclose = () => {
        console.log("WebSocket เชื่อมต่อปิดตัวลงแล้ว กำลังเตรียมสถาปนาเชื่อมต่อใหม่ใน 3 วินาที...")
        setTimeout(connectWebSocket, 3000)
      }
    }

    const logWebSocketConnection = (url) => {
      console.log(`กำลังเชื่อมต่อ WebSocket ไปยัง: ${url}`)
    }

    // แสดงคลาสสีของเก้าอี้ตามข้อมูลของระบบ
    const getSeatClass = (row, col) => {
      const seatName = `${row}${col}`
      const state = seatsState.value[seatName] || 'available'
      const owner = seatsOwners.value[seatName]

      // หากอยู่ในขั้นตอนนับถอยหลังการล็อกชำระเงิน ให้แสดงเป็นสีม่วงสด (locked-by-me)
      if (isLockedState.value && localSelectedSeats.value.includes(seatName)) {
        return 'locked-by-me'
      }

      // หากเก้าอี้นี้ถูกเลือกไว้ในบัฟเฟอร์การกดของเครื่องผู้ใช้ (ก่อนกดยืนยันล็อก)
      if (localSelectedSeats.value.includes(seatName)) {
        return 'selected'
      }

      // หากเก้าอี้นี้โดนล็อกอยู่
      if (state === 'locked') {
        // หากผู้ล็อกคือตัวฉันเอง (เช่น กรณีโหลดหน้าขึ้นมาใหม่) ให้ขึ้นเป็นสีม่วงสด
        if (owner === globalState.user.email || owner === globalState.user.id) {
          return 'locked-by-me'
        }
        return 'locked'
      }

      return state
    }

    // คลิกเลือกที่นั่ง
    const handleSeatClick = (row, col) => {
      // ห้ามกดที่นั่งหากตัวผู้ใช้ส่งคำขอล็อกและกำลังนับเวลาชำระเงินค้างอยู่
      if (isLockedState.value) return

      const seatName = `${row}${col}`
      const state = seatsState.value[seatName] || 'available'

      // หากที่นั่งไม่ว่าง (โดนจองสำเร็จ หรือถูกล็อก) ห้ามกดเด็ดขาด
      if (state === 'booked' || state === 'locked') {
        return
      }

      // ตรรกะสวิตช์เลือกเข้าและเอาออก
      if (localSelectedSeats.value.includes(seatName)) {
        localSelectedSeats.value = localSelectedSeats.value.filter(s => s !== seatName)
      } else {
        localSelectedSeats.value.push(seatName)
      }
    }

    // ขอล็อกเก้าอี้ชั่วคราว 5 นาทีผ่าน API หลัก (Lock Seat Flow)
    const lockSelectedSeats = async () => {
      if (localSelectedSeats.value.length === 0) return

      try {
        const res = await fetch('/api/bookings/lock', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            showtime_id: showtimeID,
            seats: localSelectedSeats.value
          })
        })

        const data = await res.json()

        if (res.status === 201) {
          // ล็อกสำเร็จ! บันทึกข้อมูลและสตาร์ทเวลานับถอยหลังชำระเงิน
          bookingID.value = data.booking_id
          isLockedState.value = true
          countdownSeconds.value = data.countdown_s
          
          startTimer()
        } else {
          // หากติดชนแย่งจอง (409 Conflict) แจ้งเตือนและโหลดสถานะที่นั่งล่าสุดมาทับใหม่
          alert(data.error || "ไม่สามารถล็อกที่นั่งได้")
          fetchShowtimeDetails()
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการล็อกที่นั่ง: ", e)
      }
    }

    // จัดระบบเวลานับถอยหลังในการโอนเงินชำระเงินตั๋ว
    const startTimer = () => {
      clearInterval(countdownInterval)
      countdownInterval = setInterval(() => {
        if (countdownSeconds.value > 0) {
          countdownSeconds.value--
        } else {
          // เมื่อเวลานับชนเลข 0 พอดี
          handleLocalTimeout()
        }
      }, 1000)
    }

    // จัดการเหตุการณ์เมื่อหมดเวลา 5 นาทีแล้วชำระเงินไม่ทัน
    const handleLocalTimeout = () => {
      clearInterval(countdownInterval)
      isLockedState.value = false
      const expiredID = bookingID.value
      
      // ล้างตั๋วและนำส่งไปที่หน้าหมดเวลา
      localSelectedSeats.value = []
      bookingID.value = ''
      
      router.push({ name: 'BookingTimeout', params: { id: expiredID } })
    }

    // ยืนยันยอดเงินและชำระค่าตั๋ว (Confirm Payment Flow)
    const proceedToPayment = async () => {
      if (!bookingID.value) return

      try {
        const res = await fetch(`/api/bookings/${encodeURIComponent(bookingID.value)}/payment`, {
          method: 'POST'
        })

        if (res.ok) {
          clearInterval(countdownInterval)
          const finalBookingID = bookingID.value
          
          // ล้างสถานะ
          localSelectedSeats.value = []
          bookingID.value = ''
          isLockedState.value = false

          // ส่งตัวไปหน้าจอสำเร็จ confetti
          router.push({ name: 'BookingSuccess', params: { id: finalBookingID } })
        } else {
          const err = await res.json()
          alert(err.error || "เกิดข้อผิดพลาดในการชำระเงิน")
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการจ่ายเงิน: ", e)
      }
    }

    // กดยกเลิกและปล่อยที่นั่งคืนกลับโรงฉาย
    const cancelBooking = async () => {
      if (!bookingID.value) return

      try {
        const res = await fetch(`/api/bookings/${encodeURIComponent(bookingID.value)}/cancel`, {
          method: 'POST'
        })

        if (res.ok) {
          clearInterval(countdownInterval)
          
          // เคลียร์ข้อมูลจองออกทั้งหมด
          localSelectedSeats.value = []
          bookingID.value = ''
          isLockedState.value = false
          
          // รีเฟรชผัง
          fetchShowtimeDetails()
        }
      } catch (e) {
        console.error("ยกเลิกการจองตั๋วภาพยนตร์ล้มเหลว: ", e)
      }
    }

    // รูปแบบการนับเวลาถอยหลังถอยหลังสวยงาม เช่น 04:32
    const formatTime = (seconds) => {
      const mins = Math.floor(seconds / 60)
      const secs = seconds % 60
      return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
    };

    // แปลงวันจัดแสดงมาตรฐานให้เป็นสไตล์ภาษาไทยพรีเมียม (แบบเสถียร ไม่ขึ้นกับ Timezone ของเบราว์เซอร์)
    const formatThaiDate = (dateStr) => {
      if (!dateStr) return ''
      const parts = dateStr.split('-')
      if (parts.length !== 3) return dateStr
      const year = parseInt(parts[0], 10)
      const month = parseInt(parts[1], 10) - 1
      const day = parseInt(parts[2], 10)
      const date = new Date(year, month, day)
      const months = ['มกราคม', 'กุมภาพันธ์', 'มีนาคม', 'เมษายน', 'พฤษภาคม', 'มิถุนายน', 'กรกฎาคม', 'สิงหาคม', 'กันยายน', 'ตุลาคม', 'พฤศจิกายน', 'ธันวาคม']
      return `${date.getDate()} ${months[date.getMonth()]} ${date.getFullYear() + 543}`
    }

    // ดักจับการเปลี่ยนหน้าออกจากหน้าเลือกที่นั่งนี้เพื่อปลดล็อกที่นั่งทันที
    onBeforeRouteLeave(async (to, from, next) => {
      if (isLockedState.value) {
        // หากต้องการออกจากระบบ (ไปหน้าล็อกอิน) ให้ยกเลิกการล็อกโดยอัตโนมัติและไปหน้าล็อกอินทันทีโดยไม่ต้องถามยืนยัน
        if (to.name === 'Login') {
          await cancelBooking()
          next()
          return
        }

        const ok = confirm("คุณต้องการยกเลิกการล็อกที่นั่งและออกจากหน้านี้ทันทีใช่หรือไม่?")
        if (!ok) {
          next(false) // ยกเลิกการนำทาง
          return
        }
        
        // ยกเลิกตั๋วผ่าน API เพื่อคลายล็อกบนฐานข้อมูลทันที
        await cancelBooking()
      }
      next()
    })

    const goBack = () => {
      router.push({ name: 'Movies' })
    }

    return {
      showtime,
      movieTitle,
      rows,
      localSelectedSeats,
      allSelectedSeats,
      totalAmount,
      isLockedState,
      countdownSeconds,
      getSeatClass,
      handleSeatClick,
      lockSelectedSeats,
      proceedToPayment,
      cancelBooking,
      formatTime,
      formatThaiDate,
      goBack
    }
  }
}
</script>

<style scoped>
/* Scoped css เสริมขนาดผังที่นั่งสำหรับการตอบสนอง (Responsive Map Layout) */
.seat-map-wrapper {
  padding-top: 1.5rem;
}
</style>
