#!/bin/sh
set -eu
cd "$(dirname "$0")"
build=no
for arg do
    case "$arg" in
        --build) build=yes ;;
        --opensandbox) export COMPOSE_PROFILES=opensandbox ;;
        *) echo '用法 sh deploy/demo/start.sh [--build] [--opensandbox]' >&2; exit 2 ;;
    esac
done

compose() {
    if [ "$build" = yes ]; then
        docker compose -f compose.yaml -f compose.build.yaml "$@"
    else
        docker compose -f compose.yaml "$@"
    fi
}

temp_env=
tty_state=
bootstrap_container=
cleanup() {
    if [ -n "$tty_state" ]; then stty "$tty_state" <&3; fi
    if [ -n "$bootstrap_container" ]; then docker container rm -f "$bootstrap_container" >/dev/null 2>&1 || true; fi
    if [ -n "$temp_env" ]; then rm -f "$temp_env"; fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

umask 077
if [ ! -e app.env ]; then
    db=
    if [ -f .env ]; then
        db=$(sed -n 's/^DEMO_DB_PASSWORD=//p' .env)
    fi
    if [ -z "$db" ]; then db=$(openssl rand -hex 24); fi
    temp_env=$(mktemp .env.demo.XXXXXX)
    cat > "$temp_env" <<VARS
# PostgreSQL
POSTGRES_PASSWORD=$db

# Server
DB_DSN="host=db user=postgres password=$db dbname=learnify sslmode=disable"
VARS
    if ! ln "$temp_env" app.env && [ ! -f app.env ]; then exit 1; fi
    rm -f "$temp_env"
    temp_env=
fi

# Existing installations stored initial account credentials in these files.
for env_file in .env app.env; do
    old_credentials='^(DEMO_(DB|PLATFORM|ADMIN|LEARNER)_PASSWORD|AUTH_INITIAL_ADMIN_(USERNAME|EMAIL|PASSWORD))='
    if [ -f "$env_file" ] && LC_ALL=C grep -qE "$old_credentials" "$env_file"; then
        temp_env=$(mktemp .env.demo.XXXXXX)
        LC_ALL=C awk -v pattern="$old_credentials" '$0 !~ pattern' "$env_file" > "$temp_env"
        mv -f "$temp_env" "$env_file"
        temp_env=
    fi
done

if [ "$build" = yes ]; then compose build server web; fi
compose up -d --wait db
query() {
    compose exec -T db psql -X -v ON_ERROR_STOP=1 -U postgres -d learnify -Atc "$1"
}
platform_exists=0
organization_exists=0
if [ "$(query "SELECT to_regclass('public.\"user\"') IS NOT NULL AND to_regclass('public.organization') IS NOT NULL")" = t ]; then
    state=$(query "SELECT EXISTS (SELECT 1 FROM \"user\" WHERE user_type = 'admin')::int, EXISTS (SELECT 1 FROM organization)::int")
    IFS='|' read -r platform_exists organization_exists <<STATE
$state
STATE
fi

prompt() {
    while :; do
        printf '%s' "$1" >&3
        IFS= read -r answer <&3 || exit 1
        answer=$(printf '%s' "$answer" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
        if [ -z "$answer" ]; then continue; fi
        if [ "$#" -gt 1 ] && [ "$(fold_case "$answer")" = "$(fold_case "$2")" ]; then
            printf '%s\n' "$3" >&3
            continue
        fi
        return
    done
}

fold_case() {
    printf '%s' "$1" | LC_ALL=C tr '[:upper:]' '[:lower:]'
}

prompt_password() {
    tty_state=$(stty -g <&3)
    while :; do
        stty -echo <&3
        printf '%s密码（至少 8 字节，包含字母和数字） ' "$1" >&3
        IFS= read -r password <&3 || exit 1
        printf '\n再次输入密码: ' >&3
        IFS= read -r repeated <&3 || exit 1
        stty "$tty_state" <&3
        printf '\n' >&3
        bytes=$(printf '%s' "$password" | LC_ALL=C wc -c)
        if [ "$password" = "$repeated" ] && [ "$bytes" -ge 8 ] && [ "$bytes" -le 72 ] &&
            printf '%s' "$password" | grep -q '[[:alpha:]]' &&
            printf '%s' "$password" | grep -q '[[:digit:]]'; then
            tty_state=
            return
        fi
        printf '%s\n' '密码不一致或未满足长度和字符要求，请重试。' >&3
    done
}

if [ "$platform_exists" = 0 ] || [ "$organization_exists" = 0 ]; then
    if ! ( : </dev/tty ) 2>/dev/null; then
        echo '首次配置演示账号需要在终端中运行启动脚本。' >&2
        exit 1
    fi
    exec 3<> /dev/tty
    if [ "$platform_exists" = 0 ]; then
        prompt '平台管理员用户名: '
        platform_username=$answer
        export AUTH_INITIAL_ADMIN_USERNAME="$platform_username"
    fi
    prompt '平台管理员登录邮箱: '
    export DEMO_PLATFORM_EMAIL="$answer"
    if [ "$platform_exists" = 1 ]; then
        platform_username=$(compose exec -T db psql -X -v ON_ERROR_STOP=1 -U postgres -d learnify -At \
            -v "email=$DEMO_PLATFORM_EMAIL" <<'SQL'
SELECT username FROM "user" WHERE user_type = 'admin' AND email = :'email';
SQL
        )
    fi
    prompt_password '平台管理员: '
    export DEMO_PLATFORM_PASSWORD="$password"

    if [ "$organization_exists" = 0 ]; then
        prompt '组织名称: '
        export DEMO_ORGANIZATION_NAME="$answer"
        prompt '组织管理员用户名: ' "$platform_username" '组织管理员用户名不能与平台管理员相同，请重新输入。'
        export DEMO_ADMIN_USERNAME="$answer"
        prompt '组织管理员登录邮箱: ' "$DEMO_PLATFORM_EMAIL" '组织管理员登录邮箱不能与平台管理员相同，请重新输入。'
        export DEMO_ADMIN_EMAIL="$answer"
        prompt_password '组织管理员: '
        export DEMO_ADMIN_PASSWORD="$password"
    fi
    unset password repeated

    if [ "$platform_exists" = 0 ]; then
        export AUTH_INITIAL_ADMIN_EMAIL="$DEMO_PLATFORM_EMAIL" AUTH_INITIAL_ADMIN_PASSWORD="$DEMO_PLATFORM_PASSWORD"
        bootstrap_container=$(compose run -d --rm --no-deps \
            -e AUTH_INITIAL_ADMIN_USERNAME -e AUTH_INITIAL_ADMIN_EMAIL -e AUTH_INITIAL_ADMIN_PASSWORD server)
        bootstrap_name=$(docker inspect --format '{{.Name}}' "$bootstrap_container")
        export LEARNIFY_API_ORIGIN="http://${bootstrap_name#/}:8080"
    else
        compose up -d --no-build server
        export LEARNIFY_API_ORIGIN=http://server:8080
    fi
    compose run --rm -T --no-deps -e LEARNIFY_API_ORIGIN -e DEMO_PLATFORM_EMAIL -e DEMO_PLATFORM_PASSWORD \
        -e DEMO_ORGANIZATION_NAME -e DEMO_ADMIN_USERNAME -e DEMO_ADMIN_EMAIL -e DEMO_ADMIN_PASSWORD \
        web node --input-type=module - < seed.mjs
    if [ -n "$bootstrap_container" ]; then
        docker container rm -f "$bootstrap_container" >/dev/null
        bootstrap_container=
    fi
    unset AUTH_INITIAL_ADMIN_USERNAME AUTH_INITIAL_ADMIN_EMAIL AUTH_INITIAL_ADMIN_PASSWORD \
        DEMO_PLATFORM_EMAIL DEMO_PLATFORM_PASSWORD DEMO_ORGANIZATION_NAME DEMO_ADMIN_USERNAME DEMO_ADMIN_EMAIL DEMO_ADMIN_PASSWORD LEARNIFY_API_ORIGIN
else
    printf '%s\n' '平台管理员和组织已存在，保留当前账号和数据。'
fi

compose up -d --no-build --wait --wait-timeout 150
compose exec -T web node --input-type=module - < seed.mjs
web_address=$(compose port gateway 3000)
printf '\n'
printf '开始使用  http://%s/dashboard\n' "$web_address"
printf '平台管理  http://%s/admin/login\n' "$web_address"
# printf '学员端    http://%s/learn\n' "$web_address"
