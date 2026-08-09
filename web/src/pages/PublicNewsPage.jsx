import { useState } from 'react'
import { Header } from '../components/Header.jsx'
import { Footer } from '../components/Footer.jsx'
import { CategoryFilter } from '../components/CategoryFilter.jsx'
import { NewsList } from '../components/NewsList.jsx'
import { useNews } from '../hooks/useNews.js'

export default function PublicNewsPage() {
  const [category, setCategory] = useState(null)
  const { items, loading, loadingMore, error, hasMore, loadMore } = useNews(category)

  return (
    <div className="bg-slate-50 text-slate-900 min-h-screen flex flex-col">
      <Header />
      <main className="max-w-3xl mx-auto px-4 py-6 flex-1 w-full">
        <CategoryFilter selected={category} onSelect={setCategory} />
        <NewsList items={items} loading={loading} error={error} />
        {/* !loading — на первой загрузке hasMore ещё false (дефолт),
            но лишним условием не помешает; !error — не показывать кнопку
            поверх сообщения об ошибке загрузки первой страницы. */}
        {hasMore && !loading && !error && (
          <button
            onClick={loadMore}
            disabled={loadingMore}
            className="mt-4 mx-auto block text-sm px-4 py-2 rounded bg-white border border-slate-200 hover:bg-slate-100 disabled:opacity-60"
          >
            {loadingMore ? 'Загружаем…' : 'Загрузить ещё'}
          </button>
        )}
      </main>
      <Footer />
    </div>
  )
}
