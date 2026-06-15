import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// ตั้งค่าคอนฟิก Vite สำหรับรันหน้าบ้าน Vue 3
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 3000, // รันหน้าบ้านบนเครื่องโฮสต์ที่พอร์ต 3000
    proxy: {
      // เมื่อยิงคำขอขึ้นต้นด้วย /api ให้ทำการ Proxy ไปหลังบ้าน Go API ที่รันอยู่พอร์ต 8080 อัตโนมัติ
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      // จัดระบบการ Proxy สำหรับการยกระดับโปรโตคอล WebSocket ไปหาหลังบ้าน
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
      }
    }
  }
})
