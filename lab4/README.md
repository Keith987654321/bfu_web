# Лабораторная 4. Слои и база данных

Разделил код на handler, service и repository. Профили теперь хранятся в PostgreSQL. Настройки читаются из переменных окружения, Compose сам применяет миграцию.

## Как запустить

```sh
docker compose up --build -d
curl http://127.0.0.1:8084/users
```
