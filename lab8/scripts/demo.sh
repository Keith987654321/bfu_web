#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

http_url=${HTTP_URL:-http://localhost:8088}
https_url=${HTTPS_URL:-https://localhost:8448}
cert=${TLS_CERT:-${TLS_DIR:-.local/tls}/server.crt}
origin=${DEMO_ORIGIN:-http://localhost:5173}
password=lab8-demo-password
suffix="$(date +%s)-$$"
owner="O'Neil-$suffix"
other="Second-$suffix"

work=$(mktemp -d)
owner_path= owner_token= other_path= other_token=
cleanup() {
    if [ -n "$owner_token" ]; then
        curl --cacert "$cert" -fsS -X DELETE "$https_url$owner_path" \
            -H "Authorization: Bearer $owner_token" >/dev/null || true
    fi
    if [ -n "$other_token" ]; then
        curl --cacert "$cert" -fsS -X DELETE "$https_url$other_path" \
            -H "Authorization: Bearer $other_token" >/dev/null || true
    fi
    rm -f "$work/headers" "$work/body"
    rmdir "$work"
}
trap cleanup EXIT

check() {
    expected=$1
    url=$2
    shift 2
    status=$(curl --cacert "$cert" --retry 5 --retry-connrefused -sS \
        -D "$work/headers" -o "$work/body" -w '%{http_code}' "$@" "$url")
    if [ "$status" != "$expected" ]; then
        printf 'Ожидался HTTP %s, получен %s для %s\n' "$expected" "$status" "$url" >&2
        cat "$work/body" >&2
        exit 1
    fi
    printf '%s %s\n' "$status" "$url"
}

check 308 "$http_url/"
test "$(awk 'tolower($1) == "location:" {sub(/\r$/, "", $2); print $2}' "$work/headers")" = "$https_url/"
check 200 "$https_url/"
grep -qx 'Main Page' "$work/body"
check 200 "$https_url/static/index.html"
grep -q 'Эту страницу отдаёт Nginx' "$work/body"
check 200 "$https_url/openapi.json"
jq -e '.info.version == "8.0.0"' "$work/body" >/dev/null

check 204 "$https_url/users/1" -X OPTIONS -H "Origin: $origin" \
    -H 'Access-Control-Request-Method: PATCH' -H 'Access-Control-Request-Headers: Authorization, Content-Type'
test "$(awk 'tolower($1) == "access-control-allow-origin:" {sub(/\r$/, "", $2); print $2}' "$work/headers")" = "$origin"
check 403 "$https_url/users/1" -X OPTIONS -H 'Origin: https://unlisted.example' \
    -H 'Access-Control-Request-Method: PATCH'

register() {
    check 201 "$https_url/users" -H 'Content-Type: application/json' --data \
        "$(jq -nc --arg name "$1" --arg password "$password" '{name:$name,age:20,password:$password}')"
}
login() {
    check 200 "$https_url/auth/login" -H 'Content-Type: application/json' --data \
        "$(jq -nc --arg name "$1" --arg password "$password" '{name:$name,password:$password}')"
}

register "$owner"
owner_path=$(jq -er --arg name "$owner" 'select(.name == $name) | "/users/" + (.id|tostring)' "$work/body")
login "$owner"
owner_token=$(jq -er .token "$work/body")
register "$other"
other_path=$(jq -er '"/users/" + (.id|tostring)' "$work/body")
login "$other"
other_token=$(jq -er .token "$work/body")

check 401 "$https_url/users/me" -H "Origin: $origin"
check 403 "$https_url$other_path" -X PATCH -H "Authorization: Bearer $owner_token" \
    -H 'Content-Type: application/json' --data '{"age":26}'
check 200 "$https_url$owner_path" -X PATCH -H "Authorization: Bearer $owner_token" \
    -H 'Content-Type: application/json' --data '{"age":26}'
jq -e --arg name "$owner" '.name == $name and .age == 26' "$work/body" >/dev/null
