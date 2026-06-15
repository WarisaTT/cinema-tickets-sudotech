<template>
  <div class="movies-section">
    <h2 class="section-title">กำลังฉายตอนนี้ (Now Showing)</h2>

    <!-- แสดงรายการการ์ดภาพยนตร์ไทยยอดฮิตในระบบ Grid -->
    <div class="movies-grid">
      <div 
        v-for="movie in movies" 
        :key="movie.id" 
        class="movie-card glass-panel"
        :class="{ selected: selectedMovie && selectedMovie.id === movie.id }"
        @click="selectMovie(movie)"
      >
        <div class="movie-img-container">
          <img :src="movie.image_url" class="movie-poster" alt="หน้าปกภาพยนตร์" />
        </div>
        <div class="movie-info">
          <h3 class="movie-title">{{ movie.title }}</h3>
          <div class="movie-meta-tags">
            <span class="meta-tag tag-rating">{{ movie.rating }}</span>
            <span class="meta-tag">{{ movie.duration }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- ส่วนจัดแจงความมีอยู่ของรอบฉาย (Showtime Selector Panel) ปรากฏขึ้นเมื่อคลิกเลือกหนังเรื่องใดเรื่องหนึ่ง -->
    <div v-if="selectedMovie" class="showtime-selector-panel glass-panel">
      <h2 class="section-title" style="font-size: 1.4rem;">เลือกรอบเวลาการฉายของ: {{ selectedMovie.title }}</h2>
      
      <!-- แท็บการเลือกวันที่ฉาย (รองรับ 5 วันล่วงหน้านับจากวันนี้โดยคำนวณจากนาฬิกาเครื่อง) -->
      <div class="date-tabs-container">
        <div 
          v-for="d in dateTabs" 
          :key="d.dateString" 
          class="date-tab"
          :class="{ active: selectedDate === d.dateString }"
          @click="selectDate(d.dateString)"
        >
          <!-- แสดงชื่อวันในสัปดาห์ เช่น จ. อ. พ. หรือ วันนี้ -->
          <span class="date-tab-day">{{ d.dayLabel }}</span>
          <!-- แสดงตัวเลขวันที่และเดือน -->
          <span class="date-tab-date">{{ d.dateLabel }}</span>
        </div>
      </div>

      <!-- ส่วนการแสดงผลรอบฉายในแต่ละช่วงชั่วโมงของวันที่เลือก -->
      <div>
        <h3 style="font-size: 1rem; margin-bottom: 1rem; color: var(--text-muted);">ช่วงเวลาที่พร้อมให้บริการจอง:</h3>
        
        <!-- หากมีรอบฉายในวันนั้นๆ -->
        <div v-if="filteredShowtimes.length > 0" class="time-slots-grid">
          <button 
            v-for="st in filteredShowtimes" 
            :key="st.id" 
            class="time-slot-btn"
            @click="goToSeatMap(st.id)"
          >
            <!-- เวลาฉาย เช่น 16:00 และโรงฉาย Screen 4 -->
            <div>{{ st.time }}</div>
            <div style="font-size: 0.7rem; font-weight: 500; color: var(--text-muted); margin-top: 0.25rem;">
              {{ st.screen }} (฿{{ st.price }})
            </div>
          </button>
        </div>
        
        <!-- กรณีไม่มีรอบฉายรองรับเลยในวันดังกล่าว -->
        <div v-else style="text-align: center; padding: 2rem; color: var(--text-muted); border: 1px dashed var(--border-glass); border-radius: 10px;">
          ขออภัย ไม่มีรอบฉายสำหรับวันนี้ในระบบ กรุณาลองเลือกวันอื่น
        </div>
      </div>
    </div>

    <!-- ตั๋วหนังของฉัน (My Tickets) -->
    <div v-if="visibleBookings.length > 0" class="my-tickets-section glass-panel" style="margin-top: 3rem; padding: 2rem;">
      <h2 class="section-title" style="font-size: 1.5rem; margin-bottom: 1.5rem; display: flex; align-items: center; gap: 0.5rem; border-bottom: 1px solid rgba(255, 255, 255, 0.08); padding-bottom: 0.75rem;">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="color: var(--color-primary); -webkit-text-fill-color: initial;">
          <path d="M2 9a3 3 0 0 1 0 6v2a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-2a3 3 0 0 1 0-6V7a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v2z"/>
          <line x1="9" y1="5" x2="9" y2="19"/>
          <line x1="15" y1="5" x2="15" y2="19"/>
        </svg>
        ตั๋วหนังของฉัน (My Tickets)
      </h2>
      <div class="tickets-grid">
        <div 
          v-for="b in visibleBookings" 
          :key="b.id" 
          class="ticket-card" 
          :class="b.status"
        >
          <!-- ตั๋วฝั่งซ้าย (Main Body) -->
          <div class="ticket-main">
            <div class="ticket-header">
              <span class="ticket-id">{{ b.id }}</span>
              <span class="ticket-status-badge" :class="b.status">
                {{ formatStatus(b.status) }}
              </span>
            </div>
            <div class="ticket-movie-title">{{ b.movie ? b.movie.title : 'ไม่พบข้อมูลภาพยนตร์' }}</div>
            <div class="ticket-details">
              <div class="ticket-detail-item">
                <span class="label">วันที่ฉาย</span>
                <span class="value">{{ b.showtime ? formatThaiDate(b.showtime.date) : '-' }}</span>
              </div>
              <div class="ticket-detail-item">
                <span class="label">เวลา / โรง</span>
                <span class="value">{{ b.showtime ? b.showtime.time + ' (' + b.showtime.screen + ')' : '-' }}</span>
              </div>
              <div class="ticket-detail-item">
                <span class="label">ที่นั่ง</span>
                <span class="value">{{ b.seats.join(', ') }}</span>
              </div>
              <div class="ticket-detail-item">
                <span class="label">ราคารวม</span>
                <span class="value">฿{{ b.amount }}</span>
              </div>
            </div>
          </div>
          
          <!-- รอยปรุแยกส่วนของตั๋ว -->
          <div class="ticket-divider"></div>
          
          <!-- ตั๋วฝั่งขวา (Stub / Actions) -->
          <div class="ticket-stub">
            <div v-if="b.status === 'locked'" class="stub-countdown-container">
              <span class="stub-label">ชำระเงินภายใน</span>
              <span class="stub-timer">{{ formatBookingCountdown(b) }}</span>
              <button class="btn-primary stub-btn" @click="goToSeatMap(b.showtime_id)">ชำระเงิน</button>
            </div>
            <div v-else-if="b.status === 'success'" class="stub-barcode-container">
              <div class="barcode-lines"></div>
              <span class="barcode-label">SCAN ME</span>
            </div>
            <div v-else class="stub-expired">
              <span style="color: var(--text-muted); font-size: 0.8rem;">สิ้นสุดสิทธิ์</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRouter } from 'vue-router'

export default {
  name: 'MoviesView',
  setup() {
    const router = useRouter()
    const movies = ref([])
    const selectedMovie = ref(null)
    const showtimes = ref([])
    const dateTabs = ref([])
    const selectedDate = ref('')
    const filteredShowtimes = ref([])
    const bookings = ref([])
    const now = ref(Date.now())
    let timerInterval = null

    // คัดกรองเฉพาะตั๋วหนังที่สถานะใช้งานอยู่ (ชำระเงินสำเร็จ หรือกำลังล็อกชำระเงินอยู่)
    const visibleBookings = computed(() => {
      return bookings.value.filter(b => {
        if (b.status === 'cancelled' || b.status === 'timeout') return false
        
        // ถ้ากำลังล็อกอยู่ ต้องเช็กว่าหมดเวลา 5 นาทีตามเวลาจริงแล้วหรือยัง
        if (b.status === 'locked') {
          const lockedTime = new Date(b.locked_at).getTime()
          const elapsed = Math.floor((now.value - lockedTime) / 1000)
          if (elapsed >= 300) {
            return false // หมดเวลาแล้ว ไม่แสดง
          }
        }
        return true
      })
    })

    // ดึงรายการหนังทั้งหมดและข้อมูลการจองเมื่อคอมโพเนนต์เริ่มรัน
    onMounted(async () => {
      try {
        const res = await fetch('/api/movies')
        if (res.ok) {
          movies.value = await res.json()
          if (movies.value.length > 0) {
            selectMovie(movies.value[0])
          }
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการดึงรายการภาพยนตร์: ", e)
      }
      
      // ดึงประวัติตั๋วหนังของฉัน
      fetchMyBookings()

      // สตาร์ทตัวนับเวลาถอยหลังในฝั่งตั๋ว
      timerInterval = setInterval(() => {
        now.value = Date.now()
      }, 1000)

      generateDateTabs()
    })

    onUnmounted(() => {
      clearInterval(timerInterval)
    })

    // ดึงข้อมูลตั๋วภาพยนตร์ของฉัน
    const fetchMyBookings = async () => {
      try {
        const res = await fetch('/api/bookings')
        if (res.ok) {
          const data = await res.json()
          bookings.value = data || []
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการดึงข้อมูลการจอง: ", e)
      }
    }

    const formatStatus = (status) => {
      switch (status) {
        case 'success': return 'ชำระเงินสำเร็จ'
        case 'locked': return 'รอดำเนินการ'
        case 'timeout': return 'หมดเวลาชำระเงิน'
        case 'cancelled': return 'ยกเลิกแล้ว'
        default: return status
      }
    }

    const formatBookingCountdown = (booking) => {
      const lockedTime = new Date(booking.locked_at).getTime()
      const elapsed = Math.floor((now.value - lockedTime) / 1000)
      const remaining = 300 - elapsed
      if (remaining <= 0) {
        if (booking.status === 'locked') {
          booking.status = 'timeout'
        }
        return '00:00'
      }
      const mins = Math.floor(remaining / 60)
      const secs = remaining % 60
      return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
    }

    // ฟังก์ชันคำนวณข้อมูลวันที่ 3 วัน
    const generateDateTabs = () => {
      const tabs = []
      const daysOfWeek = ['อา.', 'จ.', 'อ.', 'พ.', 'พฤ.', 'ศ.', 'ส.']
      const months = ['ม.ค.', 'ก.พ.', 'มี.ค.', 'เม.ย.', 'พ.ค.', 'มิ.ย.', 'ก.ค.', 'ส.ค.', 'ก.ย.', 'ต.ค.', 'พ.ย.', 'ธ.ค.']

      for (let i = 0; i < 3; i++) {
        const d = new Date()
        d.setDate(d.getDate() + i)

        const year = d.getFullYear()
        const monthNum = String(d.getMonth() + 1).padStart(2, '0')
        const dateNum = String(d.getDate()).padStart(2, '0')
        const dateString = `${year}-${monthNum}-${dateNum}`

        let dayLabel = daysOfWeek[d.getDay()]
        if (i === 0) {
          dayLabel = "วันนี้"
        }

        const dateLabel = `${d.getDate()} ${months[d.getMonth()]}`

        tabs.push({
          dayLabel,
          dateLabel,
          dateString
        })
      }

      dateTabs.value = tabs
      if (tabs.length > 0) {
        selectedDate.value = tabs[0].dateString
      }
    }

    // เมื่อผู้ใช้เลือกภาพยนตร์
    const selectMovie = async (movie) => {
      selectedMovie.value = movie
      
      try {
        const res = await fetch(`/api/movies/${movie.id}/showtimes`)
        if (res.ok) {
          showtimes.value = await res.json()
          filterShowtimesByDate()
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการดึงรอบฉายหนัง: ", e)
      }
    }

    // เมื่อผู้ใช้เลือกวันที่ฉาย
    const selectDate = (dateStr) => {
      selectedDate.value = dateStr
      filterShowtimesByDate()
    }

    // ฟังก์ชันคัดกรองรอบฉายตามวันที่และหนังที่ถูกเลือก
    const filterShowtimesByDate = () => {
      if (!selectedMovie.value || showtimes.value.length === 0) {
        filteredShowtimes.value = []
        return
      }

      filteredShowtimes.value = showtimes.value.filter(st => st.date === selectedDate.value)
    }

    // เปลี่ยนหน้าพาลูกค้าไปที่ผังที่นั่งโรงหนังสำหรับรอบฉายนั้นๆ
    const goToSeatMap = (showtimeID) => {
      router.push({ name: 'SeatMap', params: { id: showtimeID } })
    }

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

    return {
      movies,
      selectedMovie,
      dateTabs,
      selectedDate,
      filteredShowtimes,
      bookings,
      visibleBookings,
      selectMovie,
      selectDate,
      goToSeatMap,
      formatStatus,
      formatBookingCountdown,
      formatThaiDate
    }
  }
}
</script>

<style scoped>
/* คอนเทนเนอร์และกริดสำหรับตั๋วของฉัน */
.my-tickets-section {
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 16px;
  backdrop-filter: blur(16px);
  margin-bottom: 2rem;
}

.tickets-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(450px, 1fr));
  gap: 1.5rem;
  margin-top: 1rem;
}

@media (max-width: 992px) {
  .tickets-grid {
    grid-template-columns: 1fr;
  }
}

/* การ์ดตั๋วสไตล์พรีเมียม */
.ticket-card {
  display: flex;
  background: rgba(17, 24, 39, 0.6);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 12px;
  overflow: hidden;
  position: relative;
  transition: all 0.3s ease;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.2);
}

.ticket-card::before, .ticket-card::after {
  content: '';
  position: absolute;
  width: 16px;
  height: 16px;
  background: #0b0f19; /* ให้กลมกลืนกับพื้นหลังหลัก */
  border-radius: 50%;
  left: calc(75% - 8px);
  z-index: 2;
  border: 1px solid rgba(255, 255, 255, 0.05);
}

.ticket-card::before {
  top: -8px;
}

.ticket-card::after {
  bottom: -8px;
}

.ticket-card.success {
  border-left: 4px solid #10b981;
  box-shadow: 0 4px 20px rgba(16, 185, 129, 0.1);
}

.ticket-card.locked {
  border-left: 4px solid #a855f7;
  box-shadow: 0 4px 20px rgba(168, 85, 247, 0.1);
}

.ticket-card.timeout, .ticket-card.cancelled {
  border-left: 4px solid #4b5563;
  opacity: 0.6;
}

/* ส่วนบอดี้ตั๋ว */
.ticket-main {
  flex: 3;
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  overflow: hidden;
}

.ticket-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.ticket-id {
  font-family: monospace;
  font-size: 0.85rem;
  color: var(--text-muted);
}

.ticket-status-badge {
  font-size: 0.75rem;
  font-weight: 700;
  padding: 0.2rem 0.6rem;
  border-radius: 9999px;
  border: 1px solid transparent;
}

.ticket-status-badge.success {
  background: rgba(16, 185, 129, 0.1);
  color: #10b981;
  border-color: rgba(16, 185, 129, 0.2);
}

.ticket-status-badge.locked {
  background: rgba(168, 85, 247, 0.1);
  color: #a855f7;
  border-color: rgba(168, 85, 247, 0.2);
  animation: pulse-border 2s infinite;
}

.ticket-status-badge.timeout, .ticket-status-badge.cancelled {
  background: rgba(75, 85, 99, 0.1);
  color: #9ca3af;
  border-color: rgba(75, 85, 99, 0.2);
}

@keyframes pulse-border {
  0%, 100% { border-color: rgba(168, 85, 247, 0.2); }
  50% { border-color: rgba(168, 85, 247, 0.6); }
}

.ticket-movie-title {
  font-size: 1.15rem;
  font-weight: 700;
  color: #ffffff;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ticket-details {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.5rem;
  font-size: 0.8rem;
  border-top: 1px dashed rgba(255, 255, 255, 0.08);
  padding-top: 0.5rem;
}

.ticket-detail-item {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.ticket-detail-item .label {
  color: var(--text-muted);
  font-size: 0.7rem;
}

.ticket-detail-item .value {
  color: #f3f4f6;
  font-weight: 600;
}

/* ส่วนขีดคั่น */
.ticket-divider {
  width: 1px;
  border-left: 1px dashed rgba(255, 255, 255, 0.08);
  margin: 0.5rem 0;
  position: relative;
}

/* ส่วนหางตั๋ว */
.ticket-stub {
  flex: 1.2;
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  text-align: center;
  min-width: 115px;
  overflow: hidden;
}

.stub-countdown-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.4rem;
  width: 100%;
}

.stub-label {
  font-size: 0.65rem;
  color: var(--text-muted);
  text-transform: uppercase;
}

.stub-timer {
  font-size: 1.1rem;
  font-weight: 700;
  color: #ef4444;
  font-family: monospace;
}

.stub-btn {
  font-size: 0.75rem;
  padding: 0.4rem 0.8rem;
  width: 100%;
  max-width: 90px;
  border-radius: 6px;
  margin-top: 0.25rem;
}

.stub-barcode-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.25rem;
  width: 100%;
}

.barcode-lines {
  width: 60px;
  height: 40px;
  background: linear-gradient(90deg, 
    #fff 0px, #fff 2px, 
    transparent 2px, transparent 4px, 
    #fff 4px, #fff 5px, 
    transparent 5px, transparent 8px, 
    #fff 8px, #fff 11px, 
    transparent 11px, transparent 12px, 
    #fff 12px, #fff 13px, 
    transparent 13px, transparent 16px, 
    #fff 16px, #fff 17px, 
    transparent 17px, transparent 20px, 
    #fff 20px, #fff 24px, 
    transparent 24px, transparent 26px, 
    #fff 26px, #fff 27px, 
    transparent 27px, transparent 30px, 
    #fff 30px, #fff 32px, 
    transparent 32px, transparent 35px, 
    #fff 35px, #fff 38px, 
    transparent 38px, transparent 40px, 
    #fff 40px, #fff 41px, 
    transparent 41px, transparent 45px, 
    #fff 45px, #fff 48px, 
    transparent 48px, transparent 50px, 
    #fff 50px, #fff 54px, 
    transparent 54px, transparent 56px, 
    #fff 56px, #fff 60px
  );
  opacity: 0.7;
}

.barcode-label {
  font-size: 0.6rem;
  font-family: monospace;
  color: var(--text-muted);
  letter-spacing: 2px;
}

.stub-expired {
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>

