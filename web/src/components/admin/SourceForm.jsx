import { useState } from 'react'

// Одна форма на создание и редактирование — поля почти совпадают,
// includeSlug различает случаи: slug задаётся только при создании
// (POST /api/sources), при редактировании (PUT /api/sources/{id}) не
// участвует вообще — он скорее идентификатор источника, чем изменяемая
// характеристика (см. app/README.md).
export function SourceForm({ initialValues, includeSlug, onSubmit, onCancel }) {
  const [name, setName] = useState(initialValues?.name ?? '')
  const [slug, setSlug] = useState(initialValues?.slug ?? '')
  const [baseUrl, setBaseUrl] = useState(initialValues?.baseUrl ?? '')
  const [error, setError] = useState(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      await onSubmit(includeSlug ? { name, slug, baseUrl } : { name, baseUrl })
    } catch (err) {
      setError(err.message)
      setSubmitting(false)
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="flex flex-col gap-2 bg-white border border-slate-200 rounded-lg p-4 max-w-md"
    >
      <input
        value={name}
        onChange={(event) => setName(event.target.value)}
        placeholder="Название"
        className="border border-slate-300 rounded px-2 py-1 text-sm"
        autoFocus
      />
      {includeSlug && (
        <input
          value={slug}
          onChange={(event) => setSlug(event.target.value)}
          placeholder="slug (например, rusraftfed)"
          className="border border-slate-300 rounded px-2 py-1 text-sm"
        />
      )}
      <input
        value={baseUrl}
        onChange={(event) => setBaseUrl(event.target.value)}
        placeholder="https://..."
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
