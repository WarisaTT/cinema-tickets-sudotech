<template>
  <div class="status-view-container">
    <!-- การ์ดกระจกฝ้าแสดงผลความสำเร็จพร้อมเอฟเฟกต์สะท้อนเงา -->
    <div class="status-card glass-panel" style="box-shadow: 0 0 30px rgba(16, 185, 129, 0.1);">
      
      <!-- ไอคอนเช็กถูกสีเขียวขอบนีออนกะพริบเบาๆ -->
      <div class="status-icon-circle icon-success">
        ✓
      </div>

      <h1 class="status-title">จองตั๋วภาพยนตร์สำเร็จ!</h1>
      <p class="status-text">ตั๋วของคุณได้รับการยืนยันการชำระเงินเรียบร้อยแล้ว</p>

      <!-- กล่องแจกแจงรายละเอียดผลการซื้อ (Receipt Details) -->
      <div v-if="booking" class="status-details-box">
        <div class="status-detail-item">
          <span class="status-detail-label">รหัสการจอง:</span>
          <span style="font-weight: 700; color: var(--color-seat-available);">{{ booking.id }}</span>
        </div>

        <div class="status-detail-item">
          <span class="status-detail-label">ภาพยนตร์:</span>
          <span style="font-weight: 600;">{{ movieTitle }}</span>
        </div>

        <div class="status-detail-item">
          <span class="status-detail-label">รอบฉาย / โรงฉาย:</span>
          <span>{{ showtimeTime }} ({{ showtimeScreen }})</span>
        </div>

        <div class="status-detail-item">
          <span class="status-detail-label">วันที่จัดแสดง:</span>
          <span>{{ formatThaiDate(showtimeDate) }}</span>
        </div>

        <div class="status-detail-item">
          <span class="status-detail-label">ที่นั่งของคุณ:</span>
          <div class="summary-seats-pills">
            <span v-for="seat in booking.seats" :key="seat" class="seat-pill" style="background: rgba(16, 185, 129, 0.15); color: var(--color-seat-available); border-color: rgba(16, 185, 129, 0.25);">
              {{ seat }}
            </span>
          </div>
        </div>

        <div class="status-detail-item" style="margin-top: 1.25rem;">
          <span class="status-detail-label">ยอดชำระเงินสุทธิ:</span>
          <span style="font-size: 1.25rem; color: #ffffff;">฿{{ booking.amount }}</span>
        </div>
      </div>

      <!-- ส่วนแจ้งข้อมูลเพิ่มเติมจำลองคูปองเข้าชม -->
      <div style="font-size: 0.8rem; color: var(--text-muted); margin-bottom: 2rem; border-top: 1px solid rgba(255,255,255,0.05); padding-top: 1rem;">
        *คุณสามารถสแกนบาร์โค้ดหรือแจ้งรหัสการจองตั๋วเพื่อเข้าโรงภาพยนตร์ได้ในวันงาน
      </div>

      <!-- ปุ่มเปลี่ยนเส้นทางหลัก -->
      <div class="status-buttons-container">
        <button class="btn-primary" @click="goHome">
          กลับสู่หน้าหลัก
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

export default {
  name: 'BookingSuccessView',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const bookingID = route.params.id

    const booking = ref(null)
    const movieTitle = ref('กำลังโหลดข้อมูลภาพยนตร์...')
    const showtimeScreen = ref('')
    const showtimeTime = ref('')
    const showtimeDate = ref('')

    onMounted(async () => {
      await fetchBookingDetails()
    })

    // ดึงรายละเอียดใบตั๋วล่าสุด
    const fetchBookingDetails = async () => {
      try {
        const res = await fetch(`/api/bookings/${encodeURIComponent(bookingID)}`)
        if (res.ok) {
          booking.value = await res.json()
          
          // โหลดรอบฉายและข้อมูลหนังเพิ่มเติมมาประกอบคำอธิบาย
          await fetchShowtimeDetails(booking.value.showtime_id)
        } else {
          // หากค้นหาไม่พบ หรือไม่มีสิทธิ์ ให้ดีดกลับไปหน้าเลือกตั๋วหนัง
          router.push({ name: 'Movies' })
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการดึงข้อมูลใบจองสำเร็จ: ", e)
      }
    }

    // ดึงรอบฉาย
    const fetchShowtimeDetails = async (showtimeID) => {
      try {
        const res = await fetch(`/api/showtimes/${showtimeID}`)
        if (res.ok) {
          const data = await res.json()
          showtimeScreen.value = data.showtime.screen
          showtimeTime.value = data.showtime.time
          showtimeDate.value = data.showtime.date
          
          // ดึงชื่อหนัง
          await fetchMovieTitle(data.showtime.movie_id)
        }
      } catch (e) {
        console.error("ผิดพลาดดึงรอบฉาย: ", e)
      }
    }

    // ดึงชื่อหนังไทย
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
        movieTitle.value = "ไม่พบภาพยนตร์ในฐานข้อมูล"
      }
    }

    // แปลงวันที่จัดงาน (แบบเสถียร ไม่ขึ้นกับ Timezone ของเบราว์เซอร์)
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

    const goHome = () => {
      router.push({ name: 'Movies' })
    }

    return {
      booking,
      movieTitle,
      showtimeScreen,
      showtimeTime,
      showtimeDate,
      formatThaiDate,
      goHome
    }
  }
}
</script>
