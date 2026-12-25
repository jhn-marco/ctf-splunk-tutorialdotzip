#!/bin/sh
set -eu

uid="${APP_UID:-1000}"
gid="${APP_GID:-1000}"
tickets="${TICKETS_DIR:-/app/tickets}"
writeups="${PORTFOLIO_DIR:-/writeups}"

if [ "$(id -u)" = "0" ]; then
  mkdir -p "$tickets" "$writeups"
  chown "$uid:$gid" "$tickets" "$writeups" 2>/dev/null || true
  exec su-exec "$uid:$gid" "$@"
fi

exec "$@"
