import { CATEGORY_LABELS } from '../constants/categories.js'
import { formatDate, truncate } from '../utils/format.js'

export function NewsCard({ news }) {
  return (
    <article className="bg-white rounded-lg shadow-sm border border-slate-100 p-4 flex gap-4">
      {news.imageUrl && (
        <img
          src={news.imageUrl}
          alt=""
          className="w-28 h-20 object-cover rounded flex-shrink-0 hidden sm:block"
        />
      )}
      <div className="min-w-0">
        <a
          href={news.url}
          target="_blank"
          rel="noopener noreferrer"
          className="font-semibold text-lg text-slate-900 hover:underline hover:text-blue-700"
        >
          {news.title}
        </a>
        <p className="text-sm text-slate-500 mt-1">
          {formatDate(news.publishedAt)} · {CATEGORY_LABELS[news.category] ?? news.category}
        </p>
        {news.summary && <p className="text-slate-700 mt-2">{truncate(news.summary, 220)}</p>}
      </div>
    </article>
  )
}
