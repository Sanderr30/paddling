import { useEffect, useState } from 'react'
import { SourceForm } from './SourceForm.jsx'
import { Spinner } from '../Spinner.jsx'
import { useAdminSources } from '../../hooks/useAdminSources.js'

function SourceRow({ source, editing, onEdit, onCancelEdit, onSubmitEdit, onToggleActive }) {
  if (editing) {
    return <SourceForm initialValues={source} includeSlug={false} onSubmit={onSubmitEdit} onCancel={onCancelEdit} />
  }

  return (
    <div
      className={
        // На мобильном — текст и кнопки в столбец (flex-col), иначе на
        // узких экранах кнопки не переносились, а наезжали поверх
        // текста (items-center по вертикали центрировал их посреди
        // трёхстрочного заголовка). На sm+ — прежняя строка.
        'border rounded-lg p-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 sm:gap-4 ' +
        (source.active ? 'border-slate-100 bg-white' : 'border-amber-300 bg-amber-50')
      }
    >
      <div className="min-w-0">
        <p className="font-medium text-slate-900">
          {source.name}
          {!source.active && <span className="ml-2 text-sm font-normal text-amber-700">неактивен</span>}
        </p>
        <p className="text-sm text-slate-500 truncate">
          {source.slug} ·{' '}
          <a href={source.baseUrl} target="_blank" rel="noopener noreferrer" className="hover:underline">
            {source.baseUrl}
          </a>
        </p>
      </div>
      <div className="flex gap-2 flex-shrink-0">
        <button onClick={onEdit} className="text-sm px-3 py-1 rounded bg-slate-100 hover:bg-slate-200 text-slate-700">
          Редактировать
        </button>
        <button
          onClick={onToggleActive}
          className={
            'text-sm px-3 py-1 rounded ' +
            (source.active
              ? 'bg-slate-100 hover:bg-slate-200 text-slate-700'
              : 'bg-blue-700 hover:bg-blue-800 text-white')
          }
        >
          {source.active ? 'Деактивировать' : 'Активировать'}
        </button>
      </div>
    </div>
  )
}

// onUnauthorized — тот же мост наружу, что и в AdminNewsTab.
export function AdminSourcesTab({ token, onUnauthorized }) {
  const { sources, loading, error, unauthorized, create, update, toggleActive } = useAdminSources(token)
  const [creating, setCreating] = useState(false)
  const [editingId, setEditingId] = useState(null)

  useEffect(() => {
    if (unauthorized) {
      onUnauthorized()
    }
  }, [unauthorized, onUnauthorized])

  if (loading) {
    return <Spinner />
  }
  if (error) {
    return <p className="text-red-600 text-center py-12">{error}</p>
  }

  return (
    <div className="flex flex-col gap-3">
      {creating ? (
        <SourceForm
          includeSlug
          onSubmit={(values) => create(values).then(() => setCreating(false))}
          onCancel={() => setCreating(false)}
        />
      ) : (
        <button
          onClick={() => setCreating(true)}
          className="self-start text-sm px-3 py-1 rounded bg-blue-700 hover:bg-blue-800 text-white"
        >
          + Добавить источник
        </button>
      )}

      {sources.length === 0 && !creating && (
        <p className="text-slate-500 text-center py-12">Источников нет.</p>
      )}

      {sources.map((source) => (
        <SourceRow
          key={source.id}
          source={source}
          editing={editingId === source.id}
          onEdit={() => setEditingId(source.id)}
          onCancelEdit={() => setEditingId(null)}
          onSubmitEdit={(values) => update(source.id, values).then(() => setEditingId(null))}
          onToggleActive={() => toggleActive(source)}
        />
      ))}
    </div>
  )
}
