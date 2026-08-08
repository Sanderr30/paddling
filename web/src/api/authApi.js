import { UnauthorizedError } from './errors.js'

const BASE_URL = '/api/auth'

// Неверный логин/пароль — тоже 401 с бэкенда (AuthenticationFailedException),
// но с телом {message: "Неверный логин или пароль", ...} — показываем его
// как есть, а не общий UnauthorizedError, чтобы форма логина явно сказала,
// что не так, а не молча вернулась к пустому полю.
export async function login(username, password) {
  const response = await fetch(`${BASE_URL}/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })

  if (response.status === 401) {
    const body = await response.json().catch(() => null)
    throw new UnauthorizedError(body?.message ?? 'Неверный логин или пароль')
  }
  if (!response.ok) {
    throw new Error(`Бэкенд ответил ${response.status}`)
  }

  const { token } = await response.json()
  return token
}
