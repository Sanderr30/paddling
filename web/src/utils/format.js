export function formatDate(iso) {
  return new Date(iso).toLocaleDateString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

export function truncate(text, max) {
  return text.length > max ? `${text.slice(0, max)}…` : text
}
