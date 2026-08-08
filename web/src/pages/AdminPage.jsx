import { useState } from 'react'
import { Header } from '../components/Header.jsx'
import { Footer } from '../components/Footer.jsx'
import { CategoryFilter } from '../components/CategoryFilter.jsx'
import { NewsList } from '../components/NewsList.jsx'
import { useApiKey } from '../hooks/useApiKey.js'
import { useAdminNews } from '../hooks/useAdminNews.js'

function ApiKeyPrompt({ onSubmit, wrongKey }) {
  const [value, setValue] = useState('')

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        onSubmit(value)
      }}
      className="max-w-sm mx-auto mt-16 flex flex-col gap-3"
    >
      <label htmlFor="api-key" className="text-sm text-slate-600">
        Ключ администратора (X-Api-Key)
      </label>
      <input
        id="api-key"
        type="password"
        value={value}
        onChange={(event) => setValue(event.target.value)}
        className="border border-slate-300 rounded px-3 py-2"
        autoFocus
      />
      {wrongKey && <p className="text-red-600 text-sm">Неверный ключ, попробуйте ещё раз.</p>}
      <button type="submit" className="bg-blue-700 text-white rounded px-3 py-2 hover:bg-blue-800">
        Войти
      </button>
    </form>
  )
}

export default function AdminPage() {
  const { apiKey, setApiKey, clearApiKey } = useApiKey()
  const [category, setCategory] = useState(null)
  const { items, loading, error, unauthorized, togglePublish } = useAdminNews(apiKey, category)

  if (!apiKey || unauthorized) {
    return (
      <div className="bg-slate-50 text-slate-900 min-h-screen flex flex-col">
        <Header />
        <main className="max-w-3xl mx-auto px-4 py-6 flex-1 w-full">
          <ApiKeyPrompt onSubmit={setApiKey} wrongKey={unauthorized && Boolean(apiKey)} />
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
          <button onClick={clearApiKey} className="text-sm text-slate-500 hover:underline">
            Выйти
          </button>
        </div>
        <CategoryFilter selected={category} onSelect={setCategory} />
        <NewsList
          items={items}
          loading={loading}
          error={error}
          renderActions={(news) => (
            <button
              onClick={() => togglePublish(news)}
              className={
                'text-sm px-3 py-1 rounded ' +
                (news.published
                  ? 'bg-slate-100 hover:bg-slate-200 text-slate-700'
                  : 'bg-blue-700 hover:bg-blue-800 text-white')
              }
            >
              {news.published ? 'Скрыть' : 'Опубликовать'}
            </button>
          )}
        />
      </main>
      <Footer />
    </div>
  )
}
