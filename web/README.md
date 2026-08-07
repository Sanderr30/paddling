# web — веб-страница (React + Vite)

Список новостей с фильтром по категории — тот же UI, что раньше был
Jinja2-страницей в Python-версии `app/`, потом коротким статическим
`index.html` (Tailwind CDN + Alpine.js) в первой Java-версии, теперь —
нормальный React-проект со сборкой.

Не JS-фреймворк ради фреймворка: страница простая (один экран, без
роутинга и форм), но раз попросили "посерьёзнее" — компонентный подход,
кастомный хук для данных, дев-сервер с hot reload и прод-сборка вместо
одного файла с CDN-скриптами.

## Как это связано с `app/`

Фронтенд — **чисто клиент** готового REST API `app/` (`GET /api/news`),
без своего сервера и без SSR. Собранные файлы (`npm run build`) кладутся
прямо в `app/src/main/resources/static/` (см. `vite.config.js` →
`build.outDir`) — Spring Boot отдаёт их сам, без Thymeleaf/контроллеров.
Один процесс, один деплой: `./gradlew bootRun` уже показывает и API, и
страницу поверх него.

## Разработка

```bash
npm install
npm run dev      # http://localhost:5173, /api/* проксируется на localhost:8081
```

Бэкенд должен быть поднят отдельно (`cd ../app && ./gradlew bootRun` +
`docker compose up -d` из корня) — дев-сервер Vite отдаёт только фронт,
API-запросы реально проксируются на живой Spring Boot (`server.proxy` в
`vite.config.js`), не мокаются.

## Сборка

```bash
npm run build     # → ../app/src/main/resources/static/, emptyOutDir: true
```

⚠️ Результат сборки **коммитится в git** вместе с исходниками — Gradle
не запускает `npm run build` сам (Node сознательно не подключён к
Gradle-сборке, не ради небольшого проекта тащить ещё один плагин), так
что `./gradlew bootRun` работает только если `static/` уже собран
заранее. Поменяли что-то в `web/` — пересоберите и закоммитьте оба
изменения одним пуш'ем.

## Структура

| Файл / папка | Назначение |
|---|---|
| `src/api/newsApi.js` | `fetchPublishedNews(category)` — обёртка над `fetch('/api/news')`, кидает `Error` на не-2xx. |
| `src/hooks/useNews.js` | Хук: грузит новости при монтировании и при смене `category`, отдаёт `{items, loading, error}`. Защита от гонки запросов (устаревший ответ после смены категории игнорируется). |
| `src/constants/categories.js` | `CATEGORY_LABELS` — те же 5 категорий и русские подписи, что были в Jinja2-версии. Ключи — то, что реально приходит в JSON (`category.value`, строчными). |
| `src/components/CategoryFilter.jsx` | Пилюли-фильтры, включая "Все" (`category === null`). |
| `src/components/NewsList.jsx`, `NewsCard.jsx` | Список карточек: loading/error/empty состояния, карточка — картинка (если есть), заголовок-ссылка, дата+категория, обрезанный `summary`. |
| `src/utils/format.js` | `formatDate` (`дд.мм.гггг`, `ru-RU`), `truncate`. |
| `vite.config.js` | `@tailwindcss/vite` (Tailwind v4, без отдельного `tailwind.config.js` — не нужен в v4), прокси `/api` на `localhost:8081` в дев-режиме, `build.outDir` в `app/`. |

## Реально проверено вживую (2026-08-07)

Дев-сервер (`npm run dev`, прокси на живой `bootRun`) и прод-сборка
(`npm run build` → `bootRun` на порту 8081, без прокси, тот же ориджин)
— оба открыты в браузере: список из 6 реальных новостей с rusraftfed.ru,
фильтр по категории (подсветка активной, корректное пустое состояние на
категориях без новостей), картинки, консоль без ошибок.
