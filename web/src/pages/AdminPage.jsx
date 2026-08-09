import { useCallback, useState } from 'react'
import { Header } from '../components/Header.jsx'
import { Footer } from '../components/Footer.jsx'
import { AdminNewsTab } from '../components/admin/AdminNewsTab.jsx'
import { AdminSourcesTab } from '../components/admin/AdminSourcesTab.jsx'
import { useAuth } from '../hooks/useAuth.js'

function LoginForm({ onLogin }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      await onLogin(username, password)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="max-w-sm mx-auto mt-16 flex flex-col gap-3">
      <label htmlFor="username" className="text-sm text-slate-600">
        Логин
      </label>
      <input
        id="username"
        type="text"
        value={username}
        onChange={(event) => setUsername(event.target.value)}
        className="border border-slate-300 rounded px-3 py-2"
        autoFocus
        autoComplete="username"
      />
      <label htmlFor="password" className="text-sm text-slate-600">
        Пароль
      </label>
      <input
        id="password"
        type="password"
        value={password}
        onChange={(event) => setPassword(event.target.value)}
        className="border border-slate-300 rounded px-3 py-2"
        autoComplete="current-password"
      />
      {error && <p className="text-red-600 text-sm">{error}</p>}
      <button
        type="submit"
        disabled={submitting}
        className="bg-blue-700 text-white rounded px-3 py-2 hover:bg-blue-800 disabled:opacity-60"
      >
        {submitting ? 'Входим…' : 'Войти'}
      </button>
    </form>
  )
}

function TabButton({ active, onClick, children }) {
  return (
    <button
      onClick={onClick}
      className={
        'px-3 py-1 rounded-full text-sm transition-colors ' +
        (active ? 'bg-blue-700 text-white' : 'bg-white border border-slate-200 hover:bg-slate-100')
      }
    >
      {children}
    </button>
  )
}

export default function AdminPage() {
  const { token, login, logout } = useAuth()
  const [tab, setTab] = useState('news')
  const [sessionExpired, setSessionExpired] = useState(false)

  // AdminNewsTab/AdminSourcesTab сообщают об истёкшем токене эффектом на
  // unauthorized (см. их код) — здесь превращаем это в реальный выход:
  // logout() чистит localStorage, !token ниже сам покажет форму логина
  // заново, sessionExpired — только чтобы показать пояснение над формой.
  const handleUnauthorized = useCallback(() => {
    logout()
    setSessionExpired(true)
  }, [logout])

  async function handleLogin(username, password) {
    await login(username, password)
    setSessionExpired(false)
  }

  if (!token) {
    return (
      <div className="bg-slate-50 text-slate-900 min-h-screen flex flex-col">
        <Header />
        <main className="max-w-3xl mx-auto px-4 py-6 flex-1 w-full">
          {sessionExpired && <p className="text-amber-700 text-center mb-4">Сессия истекла, войдите снова.</p>}
          <LoginForm onLogin={handleLogin} />
        </main>
        <Footer />
      </div>
    )
  }

  return (
    <div className="bg-slate-50 text-slate-900 min-h-screen flex flex-col">
      <Header />
      <main className="max-w-3xl mx-auto px-4 py-6 flex-1 w-full">
        <div className="flex items-center justify-between mb-6">
          <span className="text-sm font-medium text-amber-700 bg-amber-100 px-3 py-1 rounded-full">
            Режим администратора
          </span>
          <button onClick={logout} className="text-sm text-slate-500 hover:underline">
            Выйти
          </button>
        </div>
        <div className="flex gap-2 mb-6">
          <TabButton active={tab === 'news'} onClick={() => setTab('news')}>
            Новости
          </TabButton>
          <TabButton active={tab === 'sources'} onClick={() => setTab('sources')}>
            Источники
          </TabButton>
        </div>
        {tab === 'news' ? (
          <AdminNewsTab token={token} onUnauthorized={handleUnauthorized} />
        ) : (
          <AdminSourcesTab token={token} onUnauthorized={handleUnauthorized} />
        )}
      </main>
      <Footer />
    </div>
  )
}
