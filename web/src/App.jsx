import PublicNewsPage from './pages/PublicNewsPage.jsx'
import AdminPage from './pages/AdminPage.jsx'

// Два статичных экрана без in-app навигации между ними — react-router
// был бы лишней зависимостью ради одной проверки пути. /admin открывается
// прямым переходом (в закладках), не через ссылку с публичного сайта.
export default function App() {
  const isAdmin = window.location.pathname.startsWith('/admin')
  return isAdmin ? <AdminPage /> : <PublicNewsPage />
}
