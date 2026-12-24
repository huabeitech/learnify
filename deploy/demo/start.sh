#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "$*" in
  "") mode=--no-build; set -- -f compose.yaml ;;
  --build) mode=--build; set -- -f compose.yaml -f compose.build.yaml ;;
  *) echo '用法 sh deploy/demo/start.sh [--build]' >&2; exit 2 ;;
esac
umask 077
if [ ! -e .env ]; then
    db=$(openssl rand -hex 24)
    platform=$(openssl rand -hex 24)
    admin=$(openssl rand -hex 10)
    learner=$(openssl rand -hex 10)
    set -C
    cat > .env <<VARS
DEMO_DB_PASSWORD=$db
DEMO_PLATFORM_PASSWORD=P9$platform
DEMO_ADMIN_PASSWORD=A9$admin
DEMO_LEARNER_PASSWORD=L9$learner
VARS
fi

# Only read the generated keys. Never execute the contents of .env.
while IFS='=' read -r key value; do
    case "$key" in
        DEMO_DB_PASSWORD|DEMO_PLATFORM_PASSWORD|DEMO_ADMIN_PASSWORD|DEMO_LEARNER_PASSWORD)
            export "$key=$value" ;;
    esac
done < .env
: "${DEMO_ADMIN_PASSWORD:?missing demo admin password}" "${DEMO_LEARNER_PASSWORD:?missing demo learner password}"

docker compose "$@" up -d "$mode"
docker compose "$@" run --rm -T --no-deps -e DEMO_PLATFORM_PASSWORD -e DEMO_ADMIN_PASSWORD \
    -e DEMO_LEARNER_PASSWORD web node --input-type=module - < seed.mjs
printf '\n青禾学院  http://127.0.0.1:%s/login\n' "${DEMO_PORT:-3100}"
printf '学员       learner@example.com  %s\n' "$DEMO_LEARNER_PASSWORD"
printf '组织管理员 admin@example.com    %s\n' "$DEMO_ADMIN_PASSWORD"
printf '仅用于本机体验，请勿分享终端输出。修改过密码后，请使用新密码。\n'
