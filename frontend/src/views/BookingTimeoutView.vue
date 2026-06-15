<template>
  <div class="status-view-container">
    <!-- การ์ดกระจกฝ้าแสดงความล่าช้าชำระเงินหมดอายุ พร้อมเงาสีส้มทองนีออน -->
    <div class="status-card glass-panel" style="box-shadow: 0 0 30px rgba(245, 158, 11, 0.08);">
      
      <!-- ไอคอนนาฬิกาทราย/นาฬิกาหมดเวลา สีส้มนีออนกะพริบ -->
      <div class="status-icon-circle icon-timeout">
        <!-- ไอคอนหมดเวลา -->
        <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="var(--color-accent)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="10"/>
          <polyline points="12 6 12 12 16 14"/>
        </svg>
      </div>

      <h1 class="status-title">หมดเวลาทำรายการ!</h1>
      <p class="status-text">
        ที่นั่งที่เลือกถูกปลดล็อกกลับคืนสู่ระบบ เนื่องจากไม่ได้เสร็จสิ้นการชำระเงินภายในเวลา 5 นาทีที่กำหนด
      </p>

      <!-- กล่องรายละเอียดข้อมูลใบจองตั๋วที่หมดอายุเพื่ออ้างอิงการทำรายการต่อ -->
      <div v-if="booking" class="status-details-box" style="border-color: rgba(245, 158, 11, 0.15);">
        <div class="status-detail-item">
          <span class="status-detail-label">รหัสอ้างอิงการจอง:</span>
          <span style="font-weight: 700; color: var(--color-accent);">{{ booking.id }}</span>
        </div>

        <div class="status-detail-item">
          <span class="status-detail-label">ที่นั่งที่เคยระบุ:</span>
          <span>{{ formatSeats(booking.seats) }}</span>
        </div>

        <div class="status-detail-item">
          <span class="status-detail-label">สถานะปัจจุบัน:</span>
          <span class="badge badge-timeout" style="padding: 0.1rem 0.4rem;">หมดเวลากำหนด (Expired)</span>
        </div>
      </div>

      <!-- ปุ่มเปลี่ยนเส้นทางอำนวยความสะดวกให้กลับไปแก้ตัวใหม่ที่หน้าห้องจองเดิมได้ทันที -->
      <div class="status-buttons-container">
        <button class="btn-secondary" @click="goHome">
          กลับหน้าหลัก
        </button>
        <button 
          v-if="booking" 
          class="btn-primary" 
          style="background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%); box-shadow: 0 4px 15px rgba(245, 158, 11, 0.3);"
          @click="retryBooking"
        >
          เลือกที่นั่งอีกครั้ง
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

export default {
  name: 'BookingTimeoutView',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const bookingID = route.params.id

    const booking = ref(null)

    onMounted(async () => {
      await fetchExpiredBookingDetails()
    })

    // ดึงประวัติใบสั่งซื้อตั๋วที่ค้างเพื่อชี้พิกัดไปรอบภาพยนตร์
    const fetchExpiredBookingDetails = async () => {
      try {
        const res = await fetch(`/api/bookings/${encodeURIComponent(bookingID)}`)
        if (res.ok) {
          booking.value = await res.json()
        }
      } catch (e) {
        console.error("ผิดพลาดดึงข้อมูลใบจองหมดอายุ: ", e)
      }
    }

    // อำนวยความสะดวกในการกดรีเทรดดีดตัวพาผู้ใช้เข้าห้องผังเดิมทันที
    const retryBooking = () => {
      if (booking.value) {
        router.push({ name: 'SeatMap', params: { id: booking.value.showtime_id } })
      }
    }

    const goHome = () => {
      router.push({ name: 'Movies' })
    }

    // ฟอร์แมตชื่อที่นั่ง
    const formatSeats = (seats) => {
      if (!seats) return ''
      return seats.join(', ')
    }

    return {
      booking,
      retryBooking,
      goHome,
      formatSeats
    }
  }
}
</script>
