#!/bin/sh
set -eu

wrap() {
  golines --base-formatter=gofmt --max-len=100 --ignore-generated "$@"
}

format() {
  golangci-lint fmt "$@" ./server/... ./shared/...
  if [ -f agent/go.mod ]; then
    (cd agent && golangci-lint fmt "$@" ./...)
  fi
}

mode=${1:-}
set -- server shared
if [ -f agent/go.mod ]; then set -- "$@" agent; fi

case "$mode" in
  write)
    wrap --write-output "$@"
    format
    # 整理导入后再检查一次长行。
    wrap --write-output "$@"
    ;;
  check)
    format --diff
    files=$(wrap --list-files "$@")
    if [ -n "$files" ]; then
      printf '以下文件需要运行 task fmt:go\n%s\n' "$files" >&2
      exit 1
    fi
    ;;
  *) echo '用法 sh scripts/format-go.sh write|check' >&2; exit 2 ;;
esac
