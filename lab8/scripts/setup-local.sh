#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
umask 077

if [ ! -e .env ]; then
    jwt_secret=$(openssl rand -hex 32)
    postgres_password=$(openssl rand -hex 24)
    {
        printf 'JWT_SECRET=%s\n' "$jwt_secret"
        printf 'POSTGRES_PASSWORD=%s\n' "$postgres_password"
        printf 'CORS_ALLOWED_ORIGINS=http://localhost:5173\n'
    } > .env
fi

mkdir -p .local/tls
cert=.local/tls/server.crt
key=.local/tls/server.key
if [ ! -e "$cert" ] && [ ! -e "$key" ]; then
    openssl req -x509 -newkey rsa:2048 -sha256 -nodes -days 365 \
        -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1' \
        -out "$cert" -keyout "$key"
elif [ ! -f "$cert" ] || [ ! -f "$key" ]; then
    printf '%s\n' 'Both server.crt and server.key are required in .local/tls' >&2
    exit 1
fi
