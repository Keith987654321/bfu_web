# Лабораторная 7. Транзакции и индексы

Профиль и событие регистрации теперь записываются в одной транзакции. Добавил `PATCH`, чтобы при параллельных правках разных полей обе сохранялись. События ищутся по индексу, а счётчики для списка считаются одним запросом.

## Как запустить

```sh
export JWT_SECRET="$(openssl rand -hex 32)"
docker compose up --build -d
curl 'http://127.0.0.1:8087/users?include_event_count=true'
```

Сравнить планы запросов можно через `docker compose exec -T postgres psql -U miniserver -d miniserver < scripts/explain.sql`.
