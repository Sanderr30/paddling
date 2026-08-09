import { useEffect, useState } from 'react'
import { CategoryFilter } from '../CategoryFilter.jsx'
import { NewsList } from '../NewsList.jsx'
import { EditNewsForm } from './EditNewsForm.jsx'
import { useAdminNews } from '../../hooks/useAdminNews.js'

// onUnauthorized — мост наружу: AdminPage сам решает, что значит "сессия
// протухла" (сброс токена, возврат к форме логина), этот компонент
// только сообщает о факте через эффект на unauthorized.
export function AdminNewsTab({ token, onUnauthorized }) {
  const [category, setCategory] = useState(null)
  const [editingId, setEditingId] = useState(null)
  const { items, loading, error, unauthorized, togglePublish, updateNews } = useAdminNews(token, category)

  useEffect(() => {
    if (unauthorized) {
      onUnauthorized()
    }
  }, [unauthorized, onUnauthorized])

  return (
    <>
      <CategoryFilter selected={category} onSelect={setCategory} />
      <NewsList
        items={items}
        loading={loading}
        error={error}
        renderActions={(news) => {
          if (editingId === news.id) {
            return (
              <EditNewsForm
                news={news}
                onSave={(values) => updateNews(news.id, values).then(() => setEditingId(null))}
                onCancel={() => setEditingId(null)}
              />
            )
          }
          return (
            <div className="flex gap-2">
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
              <button
                onClick={() => setEditingId(news.id)}
                className="text-sm px-3 py-1 rounded bg-slate-100 hover:bg-slate-200 text-slate-700"
              >
                Редактировать
              </button>
            </div>
          )
        }}
      />
    </>
  )
}
