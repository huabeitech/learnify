#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "$*" in
  "") mode=--no-build; set -- -f compose.yaml ;;
  --build) mode=--build; set -- -f compose.yaml -f compose.build.yaml ;;
  *) echo '用法 sh deploy/demo/start.sh [--build]' >&2; exit 2 ;;
esac
umask 077

# Read the generated credentials without evaluating the file as shell code.
read_passwords() {
    db= platform= admin= learner=
    while IFS='=' read -r key value || [ -n "$key" ]; do
        case "$key" in
            DEMO_DB_PASSWORD|POSTGRES_PASSWORD) db=$value ;;
            DEMO_PLATFORM_PASSWORD|AUTH_INITIAL_ADMIN_PASSWORD) platform=$value ;;
            DEMO_ADMIN_PASSWORD) admin=$value ;;
            DEMO_LEARNER_PASSWORD) learner=$value ;;
        esac
    done < "$1"
}

require_passwords() {
    if [ -z "$db" ] || [ -z "$platform" ] || [ -z "$admin" ] || [ -z "$learner" ]; then
        echo "演示账号或数据库密码缺失，请检查 $1。" >&2
        exit 1
    fi
}

temp_env=
trap '[ -z "$temp_env" ] || rm -f "$temp_env"' EXIT
trap 'exit 1' HUP INT TERM

if [ ! -e app.env ]; then
    db= platform= admin= learner=
    if [ -f .env ]; then
        read_passwords .env
    fi
    if [ -n "$db$platform$admin$learner" ]; then
        require_passwords .env
    else
        db=$(openssl rand -hex 24)
        platform=P9$(openssl rand -hex 24)
        admin=A9$(openssl rand -hex 10)
        learner=L9$(openssl rand -hex 10)
    fi

    temp_env=$(mktemp .env.demo.XXXXXX)
    cat > "$temp_env" <<VARS
# PostgreSQL
POSTGRES_PASSWORD=$db

# Server
DB_DSN="host=db user=postgres password=$db dbname=learnify sslmode=disable"
AUTH_INITIAL_ADMIN_USERNAME=platform
AUTH_INITIAL_ADMIN_EMAIL=platform@example.com
AUTH_INITIAL_ADMIN_PASSWORD=$platform

# Demo seed accounts
DEMO_ADMIN_PASSWORD=$admin
DEMO_LEARNER_PASSWORD=$learner
VARS
    if ! ln "$temp_env" app.env && [ ! -f app.env ]; then
        exit 1
    fi
    rm -f "$temp_env"
    temp_env=
fi

read_passwords app.env
require_passwords app.env
export DEMO_PLATFORM_PASSWORD="$platform" DEMO_ADMIN_PASSWORD="$admin" DEMO_LEARNER_PASSWORD="$learner"

docker compose "$@" up -d "$mode"
docker compose "$@" run --rm -T --no-deps -e DEMO_PLATFORM_PASSWORD -e DEMO_ADMIN_PASSWORD \
    -e DEMO_LEARNER_PASSWORD web node --input-type=module - < seed.mjs

if [ -f .env ] && LC_ALL=C grep -qE '^DEMO_(DB|PLATFORM|ADMIN|LEARNER)_PASSWORD=' .env; then
    temp_env=$(mktemp .env.demo.XXXXXX)
    awk '!/^DEMO_(DB|PLATFORM|ADMIN|LEARNER)_PASSWORD=/' .env > "$temp_env"
    mv -f "$temp_env" .env
    temp_env=
fi

web_address=$(docker compose "$@" port web 3000)
printf '\n青禾学院  http://%s/login\n' "$web_address"
printf '学员       learner@example.com  %s\n' "$DEMO_LEARNER_PASSWORD"
printf '组织管理员 admin@example.com    %s\n' "$DEMO_ADMIN_PASSWORD"
printf '仅用于本机体验，请勿分享终端输出。修改过密码后，请使用新密码。\n'
