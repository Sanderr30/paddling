import { useState } from 'react'
import { CATEGORY_LABELS } from '../../constants/categories.js'

// Правит title/category/summary/imageUrl — ровно то, что принимает
// PUT /api/news/{id} (см. app/README.md). url/publishedAt/sourceId не
// редактируются нигде, в т.ч. здесь — форма их и не показывает.
export function EditNewsForm({ news, onSave, onCancel }) {
  const [title, setTitle] = useState(news.title)
  const [category, setCategory] = useState(news.category)
  const [summary, setSummary] = useState(news.summary ?? '')
  const [imageUrl, setImageUrl] = useState(news.imageUrl ?? '')
  const [error, setError] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      // category у нас в JSON приходит строчными ("gear"), бэкенд же
      // ждёт Enum.name() ("GEAR") — тот же toUpperCase(), что и в
      // newsApi.js для query-параметра фильтра.
      await onSave({ title, category: category.toUpperCase(), summary, imageUrl: imageUrl || null })
    } catch (err) {
      setError(err.message)
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-2 mt-2 max-w-md">
      <input
        value={title}
        onChange={(event) => setTitle(event.target.value)}
        placeholder="Заголовок"
        className="border border-slate-300 rounded px-2 py-1 text-sm"
      />
      <select
        value={category}
        onChange={(event) => setCategory(event.target.value)}
        className="border border-slate-300 rounded px-2 py-1 text-sm"
      >
        {Object.entries(CATEGORY_LABELS).map(([value, label]) => (
          <option key={value} value={value}>
            {label}
          </option>
        ))}
      </select>
      <textarea
        value={summary}
        onChange={(event) => setSummary(event.target.value)}
        rows={3}
        placeholder="Краткое описание"
        className="border border-slate-300 rounded px-2 py-1 text-sm"
      />
      <input
        value={imageUrl}
        onChange={(event) => setImageUrl(event.target.value)}
        placeholder="URL картинки (необязательно)"
        className="border border-slate-300 rounded px-2 py-1 text-sm"
      />
      {error && <p className="text-red-600 text-xs">{error}</p>}
      <div className="flex gap-2">
        <button
          type="submit"
          disabled={submitting}
          className="text-sm px-3 py-1 rounded bg-blue-700 hover:bg-blue-800 text-white disabled:opacity-60"
        >
          {submitting ? 'Сохраняем…' : 'Сохранить'}
        </button>
        <button
          type="button"
          onClick={onCancel}
          className="text-sm px-3 py-1 rounded bg-slate-100 hover:bg-slate-200 text-slate-700"
        >
          Отмена
        </button>
      </div>
    </form>
  )
}
