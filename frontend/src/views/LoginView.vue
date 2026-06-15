<template>
  <div class="login-container">
    <!-- กล่องล็อกอินกระจกฝ้าพรีเมียม -->
    <div class="login-card glass-panel">
      <!-- ไอคอน SVG ม้วนฟิล์มภาพยนตร์สำหรับหน้าล็อกอิน -->
      <div class="login-logo">
        <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="var(--color-primary)" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
          <rect x="2" y="2" width="20" height="20" rx="2.18" ry="2.18"/>
          <line x1="7" y1="2" x2="7" y2="22"/>
          <line x1="17" y1="2" x2="17" y2="22"/>
          <line x1="2" y1="12" x2="22" y2="12"/>
          <line x1="2" y1="7" x2="7" y2="7"/>
          <line x1="2" y1="17" x2="7" y2="17"/>
          <line x1="17" y1="7" x2="22" y2="7"/>
          <line x1="17" y1="17" x2="22" y2="17"/>
        </svg>
      </div>
      <h1 class="login-title">ระบบจองตั๋วภาพยนตร์</h1>
      <p class="login-subtitle">กรุณาเข้าสู่ระบบเพื่อสำรองที่นั่งโรงภาพยนตร์ของคุณ</p>

      <!-- แบนเนอร์แสดงข้อความเตือนกรณีไม่ได้คอนฟิก หรือเชื่อมต่อล้มเหลว -->
      <div v-if="errorAlert" class="error-alert-banner">
        <div style="font-weight: 700; margin-bottom: 0.25rem;">พบปัญหาในการล็อกอิน</div>
        <div style="font-size: 0.8rem; line-height: 1.4;">{{ errorAlert }}</div>
      </div>

      <!-- กลุ่มปุ่มเข้าสู่ระบบแบบใช้งานจริง -->
      <div class="auth-buttons-group">
        <!-- 1. ปุ่มเข้าสู่ระบบ Google Sign In จริง -->
        <button class="google-btn" @click="submitGoogleLogin">
          <!-- โลโก้ Google จำลองเขียนด้วยรูป SVG -->
          <svg class="google-icon" viewBox="0 0 24 24" width="20" height="20" xmlns="http://www.w3.org/2000/svg">
            <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/>
            <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
            <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z" fill="#FBBC05"/>
            <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z" fill="#EA4335"/>
          </svg>
          Sign in with Google
        </button>

        <!-- 2. ปุ่มเข้าสู่ระบบ Firebase Authentication -->
        <button class="firebase-btn" @click="openFirebaseModal">
          <!-- ไอคอน Firebase เปลวไฟสีส้มเหลือง -->
          <svg class="firebase-icon" viewBox="0 0 24 24" width="20" height="20" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M3.89 15.75L9.36 2.18c.18-.46.85-.46 1.03 0l2.39 5.92 1.34-2.52c.16-.3-.12-.68-.43-.59l-9.8 10.76z" fill="#FFC300"/>
            <path d="M14.28 8.1l-2.39-5.92c-.18-.46-.85-.46-1.03 0L3.89 15.75c-.2.5.18.96.69.96h9.7v-8.61z" fill="#FFA000"/>
            <path d="M20.11 15.75L14.7 2.18c-.18-.46-.85-.46-1.03 0l-2.39 5.92 8.83 7.65zm.69 0a.48.48 0 01-.19.38l-9.7 5.56a.96.96 0 01-.96 0l-9.7-5.56c-.23-.13-.37-.37-.37-.64V15.7c0-.27.14-.51.37-.64l9.7-5.56a.96.96 0 01.96 0l9.7 5.56c.23.13.37.37.37.64v.05z" fill="#FFCA28"/>
            <path d="M12 21.36l-9.7-5.56c-.23-.13-.37-.37-.37-.64V15.1c0-.27.14-.51.37-.64l9.7-5.56a.96.96 0 01.96 0l9.7 5.56c.23.13.37.37.37.64v.05c0 .27-.14.51-.37.64l-9.7 5.56a.96.96 0 01-.96 0z" fill="#F57C00"/>
          </svg>
          Sign in with Firebase
        </button>
      </div>

      <!-- เส้นคั่นสไตล์หรูสำหรับตัวเลือกทดสอบระบบ -->
      <div style="margin-top: 2rem; border-top: 1px dashed rgba(255,255,255,0.08); padding-top: 1.5rem;">
        <button class="btn-link-cancel" @click="openAccountSelector">
          หรือ เข้าใช้งานระบบจำลอง (Developer Mock Login)
        </button>
      </div>
    </div>

    <!-- หน้าต่างโมดอลสำหรับป้อน Firebase ID Token -->
    <div v-if="showFirebaseModal" class="mock-accounts-modal" @click.self="closeFirebaseModal">
      <div class="accounts-card glass-panel" style="max-width: 480px; padding: 2rem 2.5rem;">
        <h2 class="login-title" style="font-size: 1.4rem; margin-bottom: 0.5rem; text-align: left;">Firebase Authentication</h2>
        <p style="font-size: 0.85rem; color: var(--text-muted); margin-bottom: 1.5rem; text-align: left; line-height: 1.45;">
          ระบุ **Firebase ID Token** (JWT Token ที่ดึงมาจาก `user.getIdToken()` ของหน้าบ้าน Firebase) เพื่อตรวจสอบสิทธิ์ผ่านหลังบ้าน
        </p>

        <div style="text-align: left; margin-bottom: 1.5rem;">
          <label class="filter-label" style="margin-bottom: 0.5rem; display: block; font-size: 0.75rem;">Firebase ID Token (JWT)</label>
          <textarea 
            v-model="firebaseTokenInput" 
            class="filter-input" 
            rows="6"
            placeholder="Paster Firebase ID Token here..."
            style="width: 100%; border-radius: 8px; font-family: monospace; font-size: 0.8rem; padding: 0.75rem; resize: vertical; min-height: 100px; background-color: #111827; border: 1px solid rgba(255,255,255,0.08); color: #fff;"
          ></textarea>
        </div>

        <div style="display: flex; gap: 1rem; justify-content: flex-end;">
          <button class="btn-secondary" style="width: auto; padding: 0.6rem 1.2rem;" @click="closeFirebaseModal">
            ยกเลิก
          </button>
          <button 
            class="btn-primary" 
            style="width: auto; padding: 0.6rem 1.5rem;" 
            :disabled="!firebaseTokenInput.trim()"
            @click="submitFirebaseLogin"
          >
            เข้าสู่ระบบ
          </button>
        </div>
      </div>
    </div>

    <!-- หน้าต่างโมดอลเลือกบัญชีผู้ใช้จำลอง (Mock Account Selector Modal) -->
    <!-- ปรากฏเฉพาะเมื่อกดลิงก์ Mock Login -->
    <div v-if="showSelector" class="mock-accounts-modal" @click.self="closeAccountSelector">
      <div class="accounts-card glass-panel">
        <h2 class="login-title" style="font-size: 1.4rem; margin-bottom: 1.5rem;">เลือกบัญชีเข้าใช้งานจำลอง</h2>
        
        <!-- รายการบัญชีที่ได้รับการ Seeding ไว้ใน MongoDB ด่านหลังบ้าน -->
        <div 
          v-for="acc in mockAccounts" 
          :key="acc.email" 
          class="account-item"
          @click="submitMockLogin(acc.email)"
        >
          <img :src="acc.avatar" class="user-avatar" style="border-color: rgba(255,255,255,0.1);" alt="รูปจำลอง" />
          <div class="account-details" style="text-align: left;">
            <div style="font-weight: 700; font-size: 0.95rem;">{{ acc.name }}</div>
            <div style="font-size: 0.8rem; color: var(--text-muted);">{{ acc.email }}</div>
          </div>
          <!-- แท็กแสดงสิทธิ์การเข้าถึงว่าเป็นลูกค้าทั่วไป หรือผู้ดูแลระบบ -->
          <span class="account-role-tag" :class="'tag-' + acc.role">
            {{ acc.role === 'admin' ? 'แอดมิน' : 'ลูกค้า' }}
          </span>
        </div>

        <button class="btn-link-cancel" style="margin-top: 1rem;" @click="closeAccountSelector">
          ยกเลิก
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { globalState } from '../main.js'

export default {
  name: 'LoginView',
  setup() {
    const router = useRouter()
    const route = useRoute()
    const showSelector = ref(false)
    const showFirebaseModal = ref(false)
    const firebaseTokenInput = ref('')
    const errorAlert = ref('')

    // ตรวจจับ Query String กรณี Redirect กลับมาและเกิดปัญหาในตัว OAuth
    if (route.query.error) {
      const err = route.query.error
      if (err === 'google_not_configured') {
        errorAlert.value = 'ระบบ Google OAuth 2.0 ยังไม่ได้รับการกำหนดค่าความปลอดภัยบนเซิร์ฟเวอร์หลังบ้าน (กรุณาระบุ GOOGLE_CLIENT_ID และ GOOGLE_CLIENT_SECRET ใน .env หรือใช้ระบบจำลองแทน)'
      } else if (err === 'authorization_code_missing') {
        errorAlert.value = 'ไม่พบสิทธิ์ Authorization Code ของ Google บัญชีผู้ใช้งาน กรุณาลองใหม่อีกครั้ง'
      } else if (err === 'failed_to_exchange_token') {
        errorAlert.value = 'ไม่สามารถแลกสิทธิ์ Token กับเซิร์ฟเวอร์ Google ได้ คาดว่าข้อมูล OAuth ล้นหรือหมดอายุ'
      } else {
        errorAlert.value = `ไม่สามารถดำเนินการเข้าสู่ระบบได้สำเร็จ: ${err}`
      }
    }

    // ข้อมูลลิสต์บัญชีผู้ใช้ตามที่ Seeder สร้างไว้ใน MongoDB เพื่อความสอดคล้อง
    const mockAccounts = [
      {
        email: 'john.doe@gmail.com',
        name: 'John Doe',
        role: 'user',
        avatar: 'https://images.unsplash.com/photo-1535713875002-d1d0cf377fde?q=80&w=150'
      },
      {
        email: 'jane@gmail.com',
        name: 'Jane Doe',
        role: 'user',
        avatar: 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?q=80&w=150'
      },
      {
        email: 'bob@gmail.com',
        name: 'Bob Smith',
        role: 'user',
        avatar: 'https://images.unsplash.com/photo-1570295999919-56ceb5ecca61?q=80&w=150'
      },
      {
        email: 'admin@cinema.com',
        name: 'Cinema Admin',
        role: 'admin',
        avatar: 'https://images.unsplash.com/photo-1472099645785-5658abf4ff4e?q=80&w=150'
      }
    ]

    const openAccountSelector = () => {
      showSelector.value = true
    }

    const closeAccountSelector = () => {
      showSelector.value = false
    }

    const openFirebaseModal = () => {
      showFirebaseModal.value = true
    }

    const closeFirebaseModal = () => {
      showFirebaseModal.value = false
      firebaseTokenInput.value = ''
    }

    // ทำการเปลี่ยนเส้นทางไปยังหน้า Authorization Screen ของ Google 
    const submitGoogleLogin = () => {
      window.location.href = '/api/auth/google'
    }

    // ล็อกอินผ่าน Firebase ID Token
    const submitFirebaseLogin = async () => {
      if (!firebaseTokenInput.value.trim()) return

      try {
        const res = await fetch('/api/auth/firebase', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ id_token: firebaseTokenInput.value.trim() })
        })

        if (res.ok) {
          const data = await res.json()
          globalState.user = data.user
          closeFirebaseModal()
          
          if (data.user.role === 'admin') {
            router.push({ name: 'Admin' })
          } else {
            router.push({ name: 'Movies' })
          }
        } else {
          const errData = await res.json()
          alert(errData.error || 'การเข้าสู่ระบบผ่าน Firebase ล้มเหลว')
        }
      } catch (e) {
        console.error(e)
        alert('เกิดข้อผิดพลาดในการเชื่อมต่อเซิร์ฟเวอร์หลังบ้าน')
      }
    }

    // ยืนยันการเข้าสู่ระบบ ส่งข้อมูลอีเมลไปตรวจและขอ Token JWT
    const submitMockLogin = async (email) => {
      try {
        const res = await fetch('/api/auth/mock-login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ email })
        })

        if (res.ok) {
          const data = await res.json()
          // บันทึกโปรไฟล์ลง global state เพื่อนำไปใช้อ่านสิทธิ์ในระบบส่วนอื่นๆ
          globalState.user = data.user
          showSelector.value = false
          
          // เปลี่ยนเส้นทางผู้ใช้ หากเป็น admin ให้เด้งไปดูระบบหลังบ้าน แต่อย่างอื่นไปหน้าเลือกตั๋วหนัง
          if (data.user.role === 'admin') {
            router.push({ name: 'Admin' })
          } else {
            router.push({ name: 'Movies' })
          }
        } else {
          const errData = await res.json()
          alert(errData.error || "ล็อกอินล้มเหลว")
        }
      } catch (e) {
        console.error("เกิดปัญหาระหว่างทำรายการ Mock Login: ", e)
        alert("เซิร์ฟเวอร์หลังบ้านขาดการเชื่อมต่อ หรือยังไม่ได้รัน docker-compose")
      }
    }

    return {
      showSelector,
      showFirebaseModal,
      firebaseTokenInput,
      errorAlert,
      mockAccounts,
      openAccountSelector,
      closeAccountSelector,
      openFirebaseModal,
      closeFirebaseModal,
      submitGoogleLogin,
      submitFirebaseLogin,
      submitMockLogin
    }
  }
}
</script>

<style scoped>
.auth-buttons-group {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.firebase-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  width: 100%;
  padding: .85rem 1.5rem;
  background-color: #1a2233;
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all .25s;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.firebase-btn:hover {
  background-color: #243049;
  border-color: #ff9100;
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(255, 145, 0, 0.15);
}

.firebase-icon {
  width: 20px;
  height: 20px;
}

.error-alert-banner {
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.2);
  border-radius: 10px;
  padding: 1rem;
  color: #f87171;
  text-align: left;
  margin-bottom: 1.75rem;
  font-size: 0.9rem;
}
</style>
