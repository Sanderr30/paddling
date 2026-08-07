import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    // Дев-сервер (npm run dev) отдаёт только фронт; API-запросы
    // проксируются на локально поднятый Spring Boot (./gradlew bootRun,
    // порт 8081) — в коде компонентов достаточно относительных путей
    // вида fetch('/api/news'), без хардкода хоста.
    proxy: {
      '/api': 'http://localhost:8081',
    },
  },
  build: {
    // npm run build кладёт готовые файлы прямо туда, откуда их отдаёт
    // Spring Boot (WelcomePageHandlerMapping подхватывает index.html как
    // страницу "/") — один процесс, один деплой, как и раньше со
    // статическим index.html, который эта сборка заменяет.
    outDir: '../app/src/main/resources/static',
    emptyOutDir: true,
  },
})
