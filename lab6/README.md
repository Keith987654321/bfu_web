# Лабораторная 6. Вход и профили

Добавил регистрацию с паролем, вход и `GET /users/me`. В PostgreSQL хранится хеш пароля. Токен выдаётся через `POST /auth/login`, с ним можно посмотреть свой профиль и изменить или удалить его.

## Как запустить

```sh
export JWT_SECRET="$(openssl rand -hex 32)"
docker compose up --build -d
```

API на `http://127.0.0.1:8086`. Для запросов к своему профилю нужен заголовок `Authorization: Bearer <token>`.
