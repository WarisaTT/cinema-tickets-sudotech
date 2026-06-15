import { createApp, reactive } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import './assets/style.css'

// 1. นำเข้าคอมโพเนนต์ Views ต่างๆ มาสแตนด์บายการแสดงผลทางหน้าจอ
import LoginView from './views/LoginView.vue'
import MoviesView from './views/MoviesView.vue'
import SeatMapView from './views/SeatMapView.vue'
import BookingSuccessView from './views/BookingSuccessView.vue'
import BookingTimeoutView from './views/BookingTimeoutView.vue'
import AdminView from './views/AdminView.vue'

// 2. สร้างโครงสร้างจัดเก็บสถานะโกลบอลร่วมกันแบบเรียบง่าย (Reactive Global State)
// สำหรับจัดเก็บโปรไฟล์และบทบาทสิทธิ์ของผู้ใช้คนปัจจุบันที่ล็อกอินอยู่
export const globalState = reactive({
  user: null, // โครงสร้าง { id, email, name, role, avatar }
  isAuthLoaded: false, // ติดตามว่าระบบโหลดข้อมูลเช็กสิทธิ์ me จากเซิร์ฟเวอร์เสร็จสิ้นแล้วหรือยัง
  async checkAuth() {
    try {
      // เรียกขอข้อมูลสิทธิ์คนจองตั๋วในปัจจุบันผ่าน API หลัก
      const res = await fetch('/api/auth/me')
      if (res.ok) {
        this.user = await res.json()
      } else {
        this.user = null
      }
    } catch (e) {
      this.user = null
    } finally {
      this.isAuthLoaded = true
    }
  }
})

// 3. กำหนดความสัมพันธ์ของเส้นทางเดินเว็บและตัวแทนแสดงผล (Routes Map)
const routes = [
  { 
    path: '/login', 
    name: 'Login', 
    component: LoginView,
    meta: { guestOnly: true } // อนุญาตให้เฉพาะผู้ที่ยังไม่เข้าระบบเข้าได้เท่านั้น
  },
  { 
    path: '/', 
    name: 'Movies', 
    component: MoviesView,
    meta: { requiresAuth: true } // บังคับว่าต้องเข้าสู่ระบบก่อน
  },
  { 
    path: '/showtimes/:id', 
    name: 'SeatMap', 
    component: SeatMapView,
    meta: { requiresAuth: true }
  },
  { 
    path: '/booking/:id/success', 
    name: 'BookingSuccess', 
    component: BookingSuccessView,
    meta: { requiresAuth: true }
  },
  { 
    path: '/booking/:id/timeout', 
    name: 'BookingTimeout', 
    component: BookingTimeoutView,
    meta: { requiresAuth: true }
  },
  { 
    path: '/admin', 
    name: 'Admin', 
    component: AdminView,
    meta: { requiresAdmin: true } // บังคับสิทธิ์ระดับแอดมินเท่านั้น
  },
  // กรณีใส่ URL มั่ว ให้ส่งกลับหน้าแรก
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

// สร้างเราเตอร์ควบคุมการเปลี่ยนหน้าเว็บ
const router = createRouter({
  history: createWebHistory(),
  routes
})

// 4. สร้างการป้องกันเส้นทางเดินระบบ (Navigation Guard) สำหรับรักษาความปลอดภัย
router.beforeEach(async (to, from, next) => {
  // ดึงประวัติสิทธิ์หากแอปเพิ่งบูตเครื่องและยังไม่เคยทำการเช็กสิทธิ์มาก่อน
  if (!globalState.isAuthLoaded) {
    await globalState.checkAuth()
  }

  const user = globalState.user

  // ด่านตรวจสำหรับแอดมิน
  if (to.matched.some(record => record.meta.requiresAdmin)) {
    if (!user) {
      next({ name: 'Login' })
    } else if (user.role !== 'admin') {
      // หากเข้าสู่ระบบแล้วแต่บทบาทไม่ใช่แอดมิน ให้ดีดกลับไปหน้าเลือกดูหนัง
      next({ name: 'Movies' })
    } else {
      next()
    }
  } 
  // ด่านตรวจการล็อกอินปกติ
  else if (to.matched.some(record => record.meta.requiresAuth)) {
    if (!user) {
      next({ name: 'Login' })
    } else {
      next()
    }
  } 
  // ป้องกันไม่ให้แอปพลิเคชันพากลับไปหน้าล็อกอินซ้ำหากเข้าระบบเสร็จแล้ว
  else if (to.matched.some(record => record.meta.guestOnly)) {
    if (user) {
      next({ name: 'Movies' })
    } else {
      next()
    }
  } 
  // นอกเหนือจากนั้นอนุญาตให้ไปได้เลย
  else {
    next()
  }
})

// 5. ติดตั้งแอปพลิเคชันเข้าสู่ตำแหน่ง Mount Node หลักของ HTML
const app = createApp(App)
app.use(router)
app.mount('#app')
