// Общий индикатор загрузки — раньше в NewsList/AdminSourcesTab был
// голый текст "Загрузка…" без анимации. Один маленький компонент вместо
// копипасты SVG в обоих местах — не отдельная библиотека, ради такого
// не нужна.
export function Spinner({ label = 'Загрузка…' }) {
  return (
    <div className="flex items-center justify-center gap-2 text-slate-500 py-12">
      <svg className="animate-spin h-4 w-4" viewBox="0 0 24 24" fill="none" aria-hidden="true">
        <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
        <path
          className="opacity-75"
          fill="currentColor"
          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
        />
      </svg>
      <span>{label}</span>
    </div>
  )
}
