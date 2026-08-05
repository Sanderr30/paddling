"""Точка входа сервиса парсеров.

Здесь будет запуск сбора новостей по источникам из parser/sources
(BeautifulSoup4 + HTTPX), реализующим порты app.application.interfaces.
Планировщик (cron на VPS или внутренний scheduler) будет вызывать
соответствующие use cases из paddling-app.
"""
