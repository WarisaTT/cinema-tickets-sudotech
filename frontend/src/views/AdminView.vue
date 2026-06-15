<template>
  <div class="admin-layout">
    
    <!-- แถบด้านซ้ายตัวนำทางสำหรับแอดมิน (Admin Sidebar) -->
    <aside class="admin-sidebar glass-panel">
      <div style="font-size: 1.1rem; font-weight: 800; padding: 0.5rem 1rem; border-bottom: 1px solid rgba(255,255,255,0.05); margin-bottom: 1rem; color: var(--color-primary);">
        Admin Panel
      </div>
      <div 
        class="admin-menu-item" 
        :class="{ active: activeTab === 'bookings' }" 
        @click="activeTab = 'bookings'"
      >
        รายการจองตั๋ว
      </div>
      <div 
        class="admin-menu-item" 
        :class="{ active: activeTab === 'logs' }" 
        @click="activeTab = 'logs'"
      >
        ประวัติ Audit Logs
      </div>
      <div 
        class="admin-menu-item" 
        :class="{ active: activeTab === 'architecture' }" 
        @click="activeTab = 'architecture'"
      >
        โครงสร้างระบบ (Interactive)
      </div>
    </aside>

    <!-- พื้นที่ทำงานฝั่งขวาหลัก (Main Content Area) -->
    <main class="admin-main-content">
      
      <!-- ----------------------------------------------------
           แท็บที่ 1: ตารางแสดงรายการจองตั๋วทั้งหมดในระบบพร้อมฟิลเตอร์
           ---------------------------------------------------- -->
      <div v-if="activeTab === 'bookings'" class="glass-panel" style="padding: 2rem;">
        <h2 class="section-title" style="font-size: 1.5rem; margin-bottom: 2rem;">รายการธุรกรรมการจองทั้งหมด</h2>
        
        <!-- แถบฟิลเตอร์ค้นหา -->
        <div class="admin-filters-bar glass-panel" style="background: rgba(255,255,255,0.01); margin-bottom: 2rem;">
          <div class="filter-group">
            <span class="filter-label">กรองตามภาพยนตร์</span>
            <select v-model="filterMovie" class="filter-input">
              <option value="all">ทั้งหมด</option>
              <option v-for="m in moviesList" :key="m.id" :value="m.id">{{ m.title }}</option>
            </select>
          </div>

          <div class="filter-group">
            <span class="filter-label">สถานะตั๋ว</span>
            <select v-model="filterStatus" class="filter-input">
              <option value="All Status">ทั้งหมด</option>
              <option value="locked">กำลังล็อกที่นั่ง</option>
              <option value="success">จองสำเร็จ</option>
              <option value="timeout">หมดเวลาล็อก</option>
              <option value="cancelled">ยกเลิกรายการ</option>
            </select>
          </div>

          <div class="filter-group">
            <span class="filter-label">วันที่รอบฉาย</span>
            <input type="date" v-model="filterDate" class="filter-input" />
          </div>

          <div class="filter-group">
            <span class="filter-label">อีเมลคนจอง</span>
            <input type="text" v-model="filterUser" class="filter-input" placeholder="ค้นหาด้วยอีเมล..." />
          </div>

          <!-- ปุ่มกระตุ้นคำขอค้นหา -->
          <button class="btn-primary" style="width: auto; padding: 0.5rem 1.5rem; margin-top: 1.1rem;" @click="fetchBookings">
            ค้นหา
          </button>
        </div>

        <!-- ตารางแสดงรายการจองสำเร็จและล็อกเก้าอี้ -->
        <div class="admin-table-container">
          <table class="admin-table">
            <thead>
              <tr>
                <th>รหัสใบจอง</th>
                <th>ภาพยนตร์</th>
                <th>โรงฉาย/รอบฉาย</th>
                <th>ที่นั่ง</th>
                <th>ผู้จอง</th>
                <th>ยอดรวม</th>
                <th>วันเวลาทำธุรกรรม</th>
                <th>สถานะ</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="b in bookings" :key="b.id">
                <td style="font-weight: 700;">{{ b.id }}</td>
                <td style="font-weight: 600;">{{ b.movie ? b.movie.title : 'กำลังโหลด...' }}</td>
                <td>{{ b.showtime ? `${b.showtime.screen} (${b.showtime.time})` : 'กำลังโหลด...' }}</td>
                <td>
                  <div class="summary-seats-pills" style="margin-top: 0;">
                    <span v-for="s in b.seats" :key="s" class="seat-pill" style="font-size: 0.75rem; padding: 0.1rem 0.4rem;">{{ s }}</span>
                  </div>
                </td>
                <td style="font-size: 0.8rem;">{{ b.user_id }}</td>
                <td style="font-weight: 700; color: #ffffff;">฿{{ b.amount }}</td>
                <td style="font-size: 0.8rem; color: var(--text-muted);">{{ formatDateTime(b.created_at) }}</td>
                <td>
                  <!-- แสดงสติ๊กเกอร์สถานะแบบสวยงาม -->
                  <span class="badge" :class="'badge-' + b.status">
                    {{ translateStatus(b.status) }}
                  </span>
                </td>
              </tr>
              <tr v-if="bookings.length === 0">
                <td colspan="8" style="text-align: center; padding: 3rem; color: var(--text-muted);">
                  ไม่พบรายการข้อมูลการจองตั๋วที่ตรงเงื่อนไขการค้นหา
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- ----------------------------------------------------
           แท็บที่ 2: แสดงประวัติความเคลื่อนไหวและความปลอดภัยระบบ (Audit Logs)
           ---------------------------------------------------- -->
      <div v-if="activeTab === 'logs'" class="glass-panel" style="padding: 2rem;">
        <h2 class="section-title" style="font-size: 1.5rem; margin-bottom: 2rem;">ประวัติบันทึกความปลอดภัยระบหลังบ้าน (Audit Logs)</h2>
        
        <div class="admin-table-container">
          <table class="admin-table">
            <thead>
              <tr>
                <th>วันเวลาเหตุการณ์</th>
                <th>ระดับล็อก (Level)</th>
                <th>ประเภทเหตุการณ์</th>
                <th>คำอธิบายเหตุการณ์รายละเอียด</th>
                <th>ผู้ดำเนินการ</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="log in auditLogs" :key="log.id">
                <td style="font-size: 0.8rem; color: var(--text-muted);">{{ formatDateTime(log.timestamp) }}</td>
                <td>
                  <span class="badge" :class="{
                    'badge-success': log.level === 'INFO',
                    'badge-timeout': log.level === 'WARN',
                    'badge-cancelled': log.level === 'ERROR'
                  }">{{ log.level }}</span>
                </td>
                <td style="font-weight: 700; color: #ffffff;">{{ translateEventName(log.event) }}</td>
                <td style="font-size: 0.85rem;">{{ log.detail }}</td>
                <td style="font-size: 0.8rem;">{{ log.user_id }}</td>
              </tr>
              <tr v-if="auditLogs.length === 0">
                <td colspan="5" style="text-align: center; padding: 3rem; color: var(--text-muted);">
                  ยังไม่พบประวัติเหตุการณ์ความปลอดภัยในระบบ
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- ----------------------------------------------------
           แท็บที่ 3: แผนภูมิแสดงโครงสร้างและสถาปัตยกรรมแบบโต้ตอบเล่นได้ (Interactive System Architecture)
           ---------------------------------------------------- -->
      <div v-if="activeTab === 'architecture'" class="glass-panel" style="padding: 2rem;">
        <h2 class="section-title" style="font-size: 1.5rem; margin-bottom: 1rem;">แผนผังสถาปัตยกรรมระบบแบบโต้ตอบได้</h2>
        <p style="color: var(--text-muted); font-size: 0.9rem; margin-bottom: 2rem;">
          จำลองขั้นตอนการส่งข้อมูลจริงภายในระบบผ่านการคลิกปุ่มเหตุการณ์ด้านล่าง เพื่อเล่นแอนิเมชันแสดงทิศทางข้อมูลและศึกษาการล็อกConcurrency สำหรับอธิบายรอบจองตั๋ว
        </p>

        <!-- กลุ่มปุ่มจำลองเล่นเส้นทางเดินข้อมูล -->
        <div style="display: flex; gap: 1rem; margin-bottom: 2.5rem; flex-wrap: wrap;">
          <button class="btn-primary" style="width: auto; padding: 0.65rem 1.25rem;" @click="simulateFlow('lock')">
            1. ขั้นตอนล็อกที่นั่ง (Lock Seat Flow)
          </button>
          <button class="btn-primary" style="width: auto; padding: 0.65rem 1.25rem; background: linear-gradient(135deg, #10b981 0%, #059669 100%); box-shadow: 0 4px 15px rgba(16,185,129,0.3);" @click="simulateFlow('pay')">
            2. ขั้นตอนจ่ายเงินสำเร็จ (Payment Success)
          </button>
          <button class="btn-primary" style="width: auto; padding: 0.65rem 1.25rem; background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%); box-shadow: 0 4px 15px rgba(245,158,11,0.3);" @click="simulateFlow('timeout')">
            3. ขั้นตอนสติกเกอร์หมดเวลา (Timeout Checker)
          </button>
        </div>

        <!-- โหนดสถาปัตยกรรมและเส้นส่งสัญญาณจำลอง -->
        <div class="arch-diagram-card glass-panel" :class="{ animating: isAnimating }">
          
          <!-- แผนผังโหนด -->
          <div class="arch-nodes-grid">
            <div class="arch-node" style="border-color: #3b82f6;">
              <div class="arch-node-icon">Frontend</div>
              <div class="arch-node-name">Frontend Web</div>
              <div class="arch-node-tech">Vue 3 / WS Client</div>
            </div>

            <div class="arch-node" style="border-color: #10b981;">
              <div class="arch-node-icon">Go Backend</div>
              <div class="arch-node-name">Go Gin Router</div>
              <div class="arch-node-tech">Gin API API</div>
            </div>

            <div class="arch-node" style="border-color: #ef4444;">
              <div class="arch-node-icon">Redis Lock</div>
              <div class="arch-node-name">Redis Memory</div>
              <div class="arch-node-tech">Lua Distributed Lock</div>
            </div>

            <div class="arch-node" style="border-color: #f59e0b;">
              <div class="arch-node-icon">MongoDB</div>
              <div class="arch-node-name">Primary DB</div>
              <div class="arch-node-tech">BSON Documents</div>
            </div>

            <div class="arch-node" style="border-color: #8b5cf6;">
              <div class="arch-node-icon">MQ Worker</div>
              <div class="arch-node-name">Redis Pub-Sub</div>
              <div class="arch-node-tech">Goroutine Worker</div>
            </div>
          </div>

          <!-- เส้นทางส่งข้อมูลแอนิเมชัน -->
          <div class="arch-connection-line">
            <!-- เม็ดส่งข้อมูลนีออนเคลื่อนย้ายไปตามโหนดต่างๆ -->
            <div class="arch-data-packet"></div>
          </div>
        </div>

        <!-- คำบรรยายขั้นตอนของเหตุการณ์ทีละ Step (สำหรับพูดสัมภาษณ์งาน) -->
        <div v-if="activeExplanation" class="status-details-box" style="margin-top: 2rem; border-left: 4px solid var(--color-primary);">
          <h4 style="font-size: 1.1rem; margin-bottom: 0.75rem; color: #ffffff;">ขั้นตอนการอธิบายแนวคิดสถาปัตยกรรม ({{ activeExplanation.title }})</h4>
          <ol style="padding-left: 1.5rem; display: flex; flex-direction: column; gap: 0.5rem; font-size: 0.9rem;">
            <li v-for="(step, index) in activeExplanation.steps" :key="index">
              {{ step }}
            </li>
          </ol>
        </div>
      </div>
    </main>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'

export default {
  name: 'AdminView',
  setup() {
    const activeTab = ref('bookings')
    const bookings = ref([])
    const auditLogs = ref([])
    const moviesList = ref([])

    // ค่าฟิลเตอร์
    const filterMovie = ref('all')
    const filterStatus = ref('All Status')
    const filterDate = ref('')
    const filterUser = ref('')

    // การจำลองแอนิเมชันสถาปัตยกรรม
    const isAnimating = ref(false)
    const activeExplanation = ref(null)

    onMounted(async () => {
      await fetchMoviesList()
      await fetchBookings()
      await fetchAuditLogs()
    })

    // ดึงรายชื่อภาพยนตร์ไทยมาใส่ใน Dropdown เลือกฟิลเตอร์
    const fetchMoviesList = async () => {
      try {
        const res = await fetch('/api/movies')
        if (res.ok) {
          moviesList.value = await res.json()
        }
      } catch (e) {
        console.error("โหลดรายชื่อหนังแอดมินล้มเหลว: ", e)
      }
    }

    // ดึงข้อมูลตั๋วจองด้วยพารามิเตอร์ฟิลเตอร์กรองข้อมูล (Joined Database Search)
    const fetchBookings = async () => {
      try {
        let url = `/api/admin/bookings?status=${filterStatus.value}&movie_id=${filterMovie.value}&date=${filterDate.value}&user_id=${filterUser.value}`
        const res = await fetch(url)
        if (res.ok) {
          bookings.value = await res.json()
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดดึงตารางจองระบบแอดมิน: ", e)
      }
    }

    // ดึงบันทึกความปลอดภัย (Audit Logs)
    const fetchAuditLogs = async () => {
      try {
        const res = await fetch('/api/admin/audit-logs')
        if (res.ok) {
          auditLogs.value = await res.json()
        }
      } catch (e) {
        console.error("โหลด Audit logs ล้มเหลว: ", e)
      }
    }

    // จัดคำแปลสถานะตั๋วแสดงในตารางให้สวยงามน่าอ่าน
    const translateStatus = (status) => {
      switch (status) {
        case 'locked': return 'กำลังล็อกชำระเงิน'
        case 'success': return 'จองตั๋วสำเร็จ'
        case 'timeout': return 'หมดเวลากรอกชำระ'
        case 'cancelled': return 'ยกเลิกรายการ'
        default: return status
      }
    }

    // แปลชื่ออีเวนต์ของประวัติล็อกระบบ
    const translateEventName = (ev) => {
      switch (ev) {
        case 'lock': return 'ล็อกที่นั่งชั่วคราว'
        case 'success': return 'จองตั๋วสำเร็จ'
        case 'timeout': return 'หมดเวลาปลดเก้าอี้'
        case 'cancelled': return 'ยกเลิกตั๋วเข้าระบบ'
        case 'seat_released': return 'คืนที่นั่งสู่ระบบ'
        case 'lock_fail': return 'ล็อกที่นั่งขัดแย้ง'
        case 'system_error': return 'ระบบทำงานผิดพลาด'
        default: return ev
      }
    }

    // ฟอร์แมต วันและเวลา
    const formatDateTime = (dateStr) => {
      if (!dateStr) return ''
      const d = new Date(dateStr)
      return `${d.toLocaleDateString('th-TH')} ${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}`
    }

    // ฟังก์ชันจำลองและเล่นแอนิเมชันสถาปัตยกรรมระบบ (Interactive Simulation)
    const simulateFlow = (type) => {
      isAnimating.value = false
      
      // หน่วงสั้นๆ เพื่อรีสตาร์ทแอนิเมชัน CSS
      setTimeout(() => {
        isAnimating.value = true
      }, 50)

      // เปลี่ยนข้อมูลคำแนะนำทีละ Step ตามอีเวนต์ที่แอดมินคลิกเลือก
      if (type === 'lock') {
        activeExplanation.value = {
          title: "จำลองเส้นทางล็อกจองเก้าอี้ - Lock Seat Flow",
          steps: [
            "ขั้นตอนที่ 1: หน้าบ้าน Vue 3 ยิง POST /api/bookings/lock พร้อมส่งไอดีรอบฉายและเบอร์ที่นั่ง (เช่น E6, E7) ขึ้นมาหา Go Backend",
            "ขั้นตอนที่ 2: Go Backend (Gin) ดักสิทธิ์ความปลอดภัย และรัน Redis Lua Script เพื่อขอล็อกเก้าอี้ NX (Not Exists) ในแคช Redis Atomic Operation ทันที 5 นาที",
            "ขั้นตอนที่ 3: หากล็อกแคชสำเร็จ Go Backend บันทึกข้อมูลตั๋วสถานะ 'locked' และ LockedAt ลงสู่ฐานข้อมูล MongoDB",
            "ขั้นตอนที่ 4: ระบบยิงแจ้งเตือนเหตุการณ์ลง Redis Pub-Sub Channel (Message Queue) ทันที ส่ง Asynchronous งานเบื้องหลัง",
            "ขั้นตอนที่ 5: MQ Worker ดึงเหตุการณ์มาเขียน Asynchronous Audit Log ลง Mongo และกระจายข่าวผ่าน WebSocket Hub ให้เบราว์เซอร์เพื่อนบ้านทุกคนเห็นที่นั่งเปลี่ยนเป็นสีเทาล็อกแบบเรียลไทม์พร้อมกัน"
          ]
        }
      } else if (type === 'pay') {
        activeExplanation.value = {
          title: "จำลองเส้นทางการชำระค่าตั๋วสำเร็จ - Payment Success Flow",
          steps: [
            "ขั้นตอนที่ 1: ลูกค้ากดคลิกยืนยันการจ่ายเงิน หน้าบ้านยิง POST /api/bookings/{booking_id}/payment มาที่ Go Backend",
            "ขั้นตอนที่ 2: Go Backend ยิง Atomic Update เช็กเงื่อนไข status = 'locked' และอัปเดตเป็น 'success' ทันทีใน MongoDB ป้องกันปัญหาจ่ายซ้ำ",
            "ขั้นตอนที่ 3: สั่งปล่อยคีย์ Distributed Lock ตัวชั่วคราวออกจาก Redis เพื่อเคลียร์แรม เนื่องจากสถานะเปลี่ยนเป็นจองสำเร็จถาวรใน MongoDB แล้ว",
            "ขั้นตอนที่ 4: ส่งก้อนอีเวนต์ลง Message Queue (Redis Pub-Sub) เพื่อกระจายงาน Asynchronous ให้ Worker จัดการระบบภายนอก",
            "ขั้นตอนที่ 5: Worker ดักฟังแล้วสั่งจำลองยิงส่งข้อความส่งอีเมลยืนยันสิทธิ์ให้ลูกค้า (Mock Notification Sender) และบรอดแคสต์ WebSocket เปลี่ยนสีเก้าอี้เป็นสีแดง (Booked) บนเบราว์เซอร์ผู้ใช้รายอื่นแบบทันที"
          ]
        }
      } else if (type === 'timeout') {
        activeExplanation.value = {
          title: "จำลองการทำลายล็อกหมดเวลา 5 นาที - Timeout Background Worker",
          steps: [
            "ขั้นตอนที่ 1: Background Goroutine ลูปกวาดล้างรัน Ticker ตรวจสอบฐานข้อมูล MongoDB ทุกๆ 5 วินาทีหาตั๋วค้างจ่ายเกิน 5 นาที",
            "ขั้นตอนที่ 2: ดึงรายการตั๋วหมดอายุมาทำรายการอัปเดตสถานะแบบก้อนจาก 'locked' เป็น 'timeout' ใน MongoDB หลีกเลี่ยงความปลอดภัยซ้อน",
            "ขั้นตอนที่ 3: สั่งส่งปลดล็อกเก้าอี้ตัวดังกล่าวออกจากการคุมของ Redis Distributed Lock ทันที",
            "ขั้นตอนที่ 4: ดันเหตุการณ์ลง Redis Pub-Sub เพื่อแจ้งล้างผังและจัดทำ Async Audit Log บันทึกลงตารางความเคลื่อนไหวความปลอดภัย",
            "ขั้นตอนที่ 5: WebSocket ส่งแพ็กเกจแจ้งล้างที่นั่ง ให้เก้าอี้เปลี่ยนสถานะเป็นสีเขียว (ว่าง) บนจอผู้ใช้ทุกคน และพาเครื่องของเจ้าของตั๋วใบนั้นเข้าสู่หน้าหมดเวลารอดำเนินการ"
          ]
        }
      }
    }

    return {
      activeTab,
      bookings,
      auditLogs,
      moviesList,
      filterMovie,
      filterStatus,
      filterDate,
      filterUser,
      fetchBookings,
      translateStatus,
      translateEventName,
      formatDateTime,
      isAnimating,
      simulateFlow,
      activeExplanation
    }
  }
}
</script>

<style scoped>
/* Scoped css เสริมขนาดสำหรับส่วนแผงแอดมิน */
.dropdown-header {
  padding-bottom: 0.5rem;
}
</style>
