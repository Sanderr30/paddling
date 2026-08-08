// Общий тип ошибки для authApi.js и adminApi.js — чтобы вызывающий код
// (useAuth/useAdminNews) мог отличить "не авторизован" (нужно
// перелогиниться) от прочих сетевых сбоев (нужно просто показать текст).
export class UnauthorizedError extends Error {}
