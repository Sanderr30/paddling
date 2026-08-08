import { useCallback, useState } from 'react'

const STORAGE_KEY = 'paddling-admin-api-key'

// Ключ живёт в localStorage браузера — не идеальная модель (виден в
// devtools того, кто сидит за этой машиной), но соразмерно масштабу:
// один админ, не многопользовательская система с ролями. Тот же уровень
// упрощения, что и общий X-Api-Key на бэкенде вместо JWT/OAuth2.
export function useApiKey() {
  const [apiKey, setApiKeyState] = useState(() => localStorage.getItem(STORAGE_KEY))

  const setApiKey = useCallback((value) => {
    localStorage.setItem(STORAGE_KEY, value)
    setApiKeyState(value)
  }, [])

  const clearApiKey = useCallback(() => {
    localStorage.removeItem(STORAGE_KEY)
    setApiKeyState(null)
  }, [])

  return { apiKey, setApiKey, clearApiKey }
}
