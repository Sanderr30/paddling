import { NewsCard } from './NewsCard.jsx'

export function NewsList({ items, loading, error }) {
  if (loading) {
    return <p className="text-slate-500 text-center py-12">Загрузка…</p>
  }

  if (error) {
    return <p className="text-red-600 text-center py-12">{error}</p>
  }

  if (items.length === 0) {
    return <p className="text-slate-500 text-center py-12">Пока новостей нет.</p>
  }

  return (
    <div className="grid gap-4">
      {items.map((news) => (
        <NewsCard key={news.id} news={news} />
      ))}
    </div>
  )
}
