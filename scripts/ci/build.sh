#!/usr/bin/env bash
# Native build and integration test on a disposable Docker network. No registry credentials.
set -euo pipefail
target=${1:?expected all, server, web or agent}
case "$target" in all|server|web|agent) ;; *) exit 2 ;; esac
version=${GITHUB_REF_NAME:-dev}
if [[ ${GITHUB_REF_TYPE:-} == tag ]]; then
  [[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?$ ]] || exit 2
  version=${version#v}
else
  version=sha-${GITHUB_SHA:0:12}
fi

build() {
  local component=$1 file=$2 context=$3
  docker buildx build --load --provenance=false -f "$file" -t "learnify-ci:$component" \
    --label "org.opencontainers.image.revision=$GITHUB_SHA" \
    --label "org.opencontainers.image.version=$version" \
    --build-arg "BUILD_VERSION=$version" "$context"
}

build server server/Dockerfile .
case "$target" in
  all|web) build web web/Dockerfile web ;;
  agent)
    build agent agent/Dockerfile .
    docker run --rm --entrypoint sh learnify-ci:agent -ec '
      test "$(id -u)" != 0
      test -s /app/LICENSE.txt && test -s /app/licenses/ubuntu-packages.tsv
      test -z "$(find /app \( -name "*.go" -o -name ".git" -o -name ".env*" -o -name "config.yaml" \) -print -quit)"
    '
    ;;
esac

net="learnify-test-$$"
cleanup() {
  docker rm -fv "$net-web" "$net-server" "$net-db" >/dev/null 2>&1 || true
  docker network rm "$net" >/dev/null || true
}
docker network create "$net"
trap cleanup EXIT
db_password=$(openssl rand -hex 24)
export DEMO_PLATFORM_EMAIL=platform@example.com DEMO_PLATFORM_PASSWORD="P9$(openssl rand -hex 20)"
export DEMO_ORGANIZATION_NAME=CI DEMO_ADMIN_USERNAME=ci-admin
export DEMO_ADMIN_EMAIL=ci-admin@example.com DEMO_ADMIN_PASSWORD="A9$(openssl rand -hex 20)"
export AGENT_TOKEN
AGENT_TOKEN=$(openssl rand -hex 32)
docker run -d --name "$net-db" --network "$net" --network-alias db \
  -e POSTGRES_DB=learnify -e POSTGRES_PASSWORD="$db_password" postgres:17-alpine
for _ in {1..60}; do
  if docker exec "$net-db" pg_isready -h 127.0.0.1 -U postgres -d learnify >/dev/null; then break; fi
  sleep 1
done
docker run -d --name "$net-server" --network "$net" --network-alias backend \
  -p 127.0.0.1::8080 -e AGENT_TOKEN -e AUTH_INITIAL_ADMIN_USERNAME=platform \
  -e AUTH_INITIAL_ADMIN_EMAIL="$DEMO_PLATFORM_EMAIL" -e AUTH_INITIAL_ADMIN_PASSWORD="$DEMO_PLATFORM_PASSWORD" \
  -e "DB_DSN=host=db dbname=learnify user=postgres password=$db_password sslmode=disable" learnify-ci:server
url="http://$(docker port "$net-server" 8080/tcp)"
curl -fsS --retry 30 --retry-delay 2 --retry-all-errors "$url/api/v1/system/health" |
  jq -e '.code == 0 and .data.database == "healthy"'
case "$target" in
  all|web)
    docker run -d --name "$net-web" --network "$net" --network-alias web \
      -e LEARNIFY_API_ORIGIN=http://backend:8080 learnify-ci:web
    docker exec -i -e DEMO_PLATFORM_EMAIL -e DEMO_PLATFORM_PASSWORD -e DEMO_ORGANIZATION_NAME \
      -e DEMO_ADMIN_USERNAME -e DEMO_ADMIN_EMAIL -e DEMO_ADMIN_PASSWORD \
      "$net-web" node --input-type=module - < deploy/demo/seed.mjs
    docker exec "$net-web" node -e 'Promise.all(["/login", "/admin/login"].map(async path => {
      const response = await fetch("http://web:3000" + path);
      if (!response.ok) process.exit(1);
    }))'
    ;;
  agent)
    sandbox=(--read-only --cap-drop ALL --security-opt no-new-privileges
      --security-opt "seccomp=$PWD/deploy/docker/agent-seccomp.json"
      --tmpfs /tmp:rw,nosuid,nodev,size=512m --memory 3g --pids-limit 256)
    if docker info --format '{{json .SecurityOptions}}' | grep -q apparmor; then
      if [[ ${GITHUB_ACTIONS:-} == true && ${RUNNER_ENVIRONMENT:-} == github-hosted ]]; then
        sudo apparmor_parser -r deploy/docker/learnify-agent.apparmor
      fi
      sandbox+=(--security-opt apparmor=learnify-agent)
    fi
    docker run --rm "${sandbox[@]}" --network none --entrypoint bwrap learnify-ci:agent \
      --unshare-all --die-with-parent --new-session --dev /dev --ro-bind /usr /usr \
      --ro-bind-try /lib /lib --ro-bind-try /lib64 /lib64 -- /usr/bin/true
    docker run --rm "${sandbox[@]}" --network "$net" \
      -e AGENT_TOKEN -e LEARNIFY_SERVER_URL=http://backend:8080 learnify-ci:agent -check
    ;;
esac
