# Лабораторная 1. HTTP-сервер

Сделал простой сервер на Go и Chi. На `GET /` он отвечает `Main Page`. Для запуска добавил Docker Compose.

## Как запустить

```sh
docker compose up --build -d
curl http://127.0.0.1:8081/
```
