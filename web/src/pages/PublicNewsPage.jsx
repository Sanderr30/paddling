import { useState } from 'react'
import { Header } from '../components/Header.jsx'
import { Footer } from '../components/Footer.jsx'
import { CategoryFilter } from '../components/CategoryFilter.jsx'
import { NewsList } from '../components/NewsList.jsx'
import { useNews } from '../hooks/useNews.js'

export default function PublicNewsPage() {
  const [category, setCategory] = useState(null)
  const { items, loading, error } = useNews(category)

  return (
    <div className="bg-slate-50 text-slate-900 min-h-screen flex flex-col">
      <Header />
      <main className="max-w-3xl mx-auto px-4 py-6 flex-1 w-full">
        <CategoryFilter selected={category} onSelect={setCategory} />
        <NewsList items={items} loading={loading} error={error} />
      </main>
      <Footer />
    </div>
  )
}
