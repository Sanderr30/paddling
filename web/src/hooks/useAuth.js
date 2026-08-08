import { useCallback, useState } from 'react'
import { login as loginRequest } from '../api/authApi.js'

const STORAGE_KEY = 'paddling-admin-token'

// JWT в localStorage браузера — не идеальная модель (виден в devtools
// того, кто сидит за этой машиной), но соразмерно масштабу: один админ,
// без ролей. Токен живёт 12 часов на бэкенде (JwtService) — по истечении
// useAdminNews поймает 401 от API и попросит войти заново, отдельного
// таймера на этот случай на фронте не заводим.
export function useAuth() {
  const [token, setToken] = useState(() => localStorage.getItem(STORAGE_KEY))

  const login = useCallback(async (username, password) => {
    const issuedToken = await loginRequest(username, password) // бросает UnauthorizedError сама
    localStorage.setItem(STORAGE_KEY, issuedToken)
    setToken(issuedToken)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem(STORAGE_KEY)
    setToken(null)
  }, [])

  return { token, login, logout }
}
