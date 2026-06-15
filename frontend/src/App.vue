<template>
  <div class="app-wrapper">
    <!-- แสดงแถบนำทาง (Navbar) เฉพาะเมื่อผู้ใช้งานเข้าสู่ระบบแล้ว และไม่ได้อยู่ที่หน้า Login -->
    <nav v-if="user && currentRouteName !== 'Login'" class="navbar glass-panel">
      <!-- โลโก้ของระบบจองตั๋วภาพยนตร์ -->
      <router-link to="/" class="nav-logo">
        <!-- ไอคอน SVG ฟิล์มภาพยนตร์ แทนที่การใช้ emoji -->
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="-webkit-text-fill-color: initial; color: var(--color-primary);">
          <rect x="2" y="2" width="20" height="20" rx="2.18" ry="2.18"/>
          <line x1="7" y1="2" x2="7" y2="22"/>
          <line x1="17" y1="2" x2="17" y2="22"/>
          <line x1="2" y1="12" x2="22" y2="12"/>
          <line x1="2" y1="7" x2="7" y2="7"/>
          <line x1="2" y1="17" x2="7" y2="17"/>
          <line x1="17" y1="7" x2="22" y2="7"/>
          <line x1="17" y1="17" x2="22" y2="17"/>
        </svg>
        Cinema Booking
      </router-link>

      <!-- ลิงก์เมนูเปลี่ยนเส้นทาง -->
      <ul class="nav-links">
        <li>
          <!-- เปลี่ยนหน้าไปยังหน้ารายการภาพยนตร์หลัก -->
          <router-link to="/" class="nav-item" :class="{ active: $route.path === '/' }">
            ภาพยนตร์ทั้งหมด
          </router-link>
        </li>
        <!-- หากผู้ใช้งานมีบทบาทเป็น admin จะมีแถบสำหรับแผงแอดมินโผล่ขึ้นมาให้เรียกใช้ -->
        <li v-if="user.role === 'admin'">
          <router-link to="/admin" class="nav-item" :class="{ active: $route.path === '/admin' }">
            แผงควบคุมแอดมิน
          </router-link>
        </li>
      </ul>

      <!-- ส่วนโปรไฟล์ผู้ใช้ด้านขวาพร้อมปุ่มออกจากระบบ -->
      <div class="user-profile-menu" @click="toggleDropdown">
        <img :src="user.avatar" class="user-avatar" referrerpolicy="no-referrer" alt="โปรไฟล์ผู้ใช้" />
        <span class="user-name-label">{{ user.name }}</span>
        
        <!-- เมนูย่อยเมื่อกดโปรไฟล์เพื่อออกจากระบบ -->
        <div v-if="showDropdown" class="profile-dropdown-menu glass-panel">
          <div class="dropdown-header">
            <strong>{{ user.email }}</strong>
            <div class="user-role-badge" :class="user.role">{{ user.role === 'admin' ? 'ผู้ดูแลระบบ' : 'ลูกค้าทั่วไป' }}</div>
          </div>
          <button class="dropdown-logout-btn" @click="handleLogout">
            ออกจากระบบ
          </button>
        </div>
      </div>
    </nav>

    <!-- พื้นที่สำหรับแสดงเนื้อหาของแต่ละ View ตามระบบเปลี่ยนเส้นทางของ Vue Router -->
    <main class="main-content-area">
      <router-view />
    </main>
  </div>
</template>

<script>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { globalState } from './main.js'

export default {
  name: 'App',
  setup() {
    const router = useRouter()
    const route = useRoute()
    const showDropdown = ref(false)

    // เข้าถึงสถานะผู้ใช้งานจากตัวแปรโกลบอล (Global State)
    const user = computed(() => globalState.user)

    // อ่านชื่อเส้นทางปัจจุบันเพื่อนำไปเช็กการปิดแถบนำทางในหน้าเข้าสู่ระบบ
    const currentRouteName = computed(() => route.name)

    // แสดง/ซ่อน เมนูแบบดรอปดาวน์ข้อมูลผู้ใช้
    const toggleDropdown = () => {
      showDropdown.value = !showDropdown.value
    }

    // ฟังก์ชันจัดการออกจากระบบ (Logout Flow)
    const handleLogout = async () => {
      try {
        // ยิงคำขอไปลบคุกกี้สิทธิ์การเชื่อมต่อที่ฝั่งหลังบ้าน
        const res = await fetch('/api/auth/logout', { method: 'POST' })
        if (res.ok) {
          // รีเซ็ตสถานะโกลบอลและดีดกลับไปหน้างล็อกอิน
          globalState.user = null
          showDropdown.value = false
          router.push({ name: 'Login' })
        }
      } catch (e) {
        console.error("เกิดข้อผิดพลาดในการออกจากระบบ: ", e)
      }
    }

    return {
      user,
      currentRouteName,
      showDropdown,
      toggleDropdown,
      handleLogout
    }
  }
}
</script>

<style scoped>
/* สไตล์ภายในสำหรับจัดการจัดวางเมนูย่อย Dropdown (Scoped CSS เพื่อความเป็นระเบียบ) */
.app-wrapper {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.main-content-area {
  flex: 1;
}

.user-profile-menu {
  position: relative;
}

.user-name-label {
  font-weight: 600;
  font-size: 0.9rem;
}

.profile-dropdown-menu {
  position: absolute;
  top: 45px;
  right: 0;
  width: 220px;
  padding: 1rem;
  z-index: 100;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.5);
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.dropdown-header {
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
  padding-bottom: 0.75rem;
  font-size: 0.85rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.user-role-badge {
  display: inline-block;
  align-self: flex-start;
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
}

.user-role-badge.admin {
  background: rgba(239, 68, 68, 0.2);
  color: #f87171;
}

.user-role-badge.user {
  background: rgba(59, 130, 246, 0.2);
  color: #60a5fa;
}

.dropdown-logout-btn {
  background: rgba(239, 68, 68, 0.1);
  color: #f87171;
  border: 1px solid rgba(239, 68, 68, 0.2);
  padding: 0.5rem;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  text-align: center;
  width: 100%;
}

.dropdown-logout-btn:hover {
  background: #ef4444;
  color: #ffffff;
}
</style>
