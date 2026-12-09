# Лабораторная 8. Nginx и HTTPS

Поставил Nginx перед API. Он принимает HTTPS, перенаправляет с HTTP и отдаёт статику. Настроил CORS и вынес проверку владельца профиля в одно место. Данные в SQL передаются через параметры.

## Как запустить

```sh
./scripts/setup-local.sh
docker compose up --build -d
curl --cacert .local/tls/server.crt https://localhost:8448/static/index.html
```

API на `https://localhost:8448`. Для проверки HTTPS, CORS и прав можно запустить `./scripts/demo.sh`.
