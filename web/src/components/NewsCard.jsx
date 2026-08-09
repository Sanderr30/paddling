import { CATEGORY_LABELS } from '../constants/categories.js'
import { formatDate, truncate } from '../utils/format.js'

// actions — опциональный React-узел (кнопки для админки). На публичной
// странице не передаётся вообще — компонент один на оба экрана, не
// дублируем разметку карточки в отдельном AdminNewsCard.
export function NewsCard({ news, actions }) {
  const isHidden = news.published === false

  return (
    <article
      className={
        'bg-white rounded-lg shadow-sm border p-4 flex flex-col sm:flex-row gap-4 ' +
        (isHidden ? 'border-amber-300 bg-amber-50' : 'border-slate-100')
      }
    >
      {news.imageUrl && (
        // На мобильном — на всю ширину сверху карточки (flex-col), на
        // sm+ — миниатюра слева от текста (flex-row). Раньше на узких
        // экранах картинка не адаптировалась, а пряталась целиком
        // (hidden sm:block) — так контент терялся, а не подстраивался.
        //
        // Через /api/images/proxy, не напрямую news.imageUrl — источники
        // (rusraftfed.ru и т.п.) не обязаны поддерживать HTTPS, а сайт сам
        // теперь на HTTPS: браузер блокирует/апгрейдит http-картинки на
        // https-странице (mixed content), апгрейд на источник без HTTPS
        // проваливается. Бэкенд сам сходит за картинкой и отдаёт её через
        // наш HTTPS (см. ImageProxyService, проверяет хост по источникам).
        <img
          src={`/api/images/proxy?url=${encodeURIComponent(news.imageUrl)}`}
          alt=""
          className="w-full h-40 sm:w-28 sm:h-20 object-cover rounded flex-shrink-0"
        />
      )}
      <div className="min-w-0 flex-1">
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
          {isHidden && <span className="ml-2 font-medium text-amber-700">скрыто</span>}
        </p>
        {news.summary && <p className="text-slate-700 mt-2">{truncate(news.summary, 220)}</p>}
        {actions && <div className="mt-3">{actions}</div>}
      </div>
    </article>
  )
}
