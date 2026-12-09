# Лабораторная 5. Тесты

Добавил тесты бизнес-логики с подменой репозитория и тесты API с PostgreSQL. Можно посмотреть покрытие кода.

## Как запустить

```sh
go test -cover ./...
docker compose --profile test run --rm tests
```

Сам API можно поднять через `docker compose up --build -d`. Он будет на порту `8085`.
