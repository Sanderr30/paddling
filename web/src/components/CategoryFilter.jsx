import { CATEGORY_LABELS } from '../constants/categories.js'

function Pill({ active, onClick, children }) {
  return (
    <button
      onClick={onClick}
      className={
        'px-3 py-1 rounded-full text-sm transition-colors ' +
        (active
          ? 'bg-blue-700 text-white'
          : 'bg-white border border-slate-200 hover:bg-slate-100')
      }
    >
      {children}
    </button>
  )
}

export function CategoryFilter({ selected, onSelect }) {
  return (
    <div className="flex flex-wrap gap-2 mb-6">
      <Pill active={selected === null} onClick={() => onSelect(null)}>
        Все
      </Pill>
      {Object.entries(CATEGORY_LABELS).map(([value, label]) => (
        <Pill key={value} active={selected === value} onClick={() => onSelect(value)}>
          {label}
        </Pill>
      ))}
    </div>
  )
}
