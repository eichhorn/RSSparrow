#!/bin/sh
set -eu
umask 077
# Each volume is mounted only by the services that need it.
generate() {
  test ! -f "$1" || { test -s "$1"; return; }
  tmp=$(mktemp "$1.XXXXXX")
  if [ "$2" = binary ]; then
    head -c 32 /dev/urandom > "$tmp"
    test "$(wc -c < "$tmp")" -eq 32
  else
    head -c 32 /dev/urandom | od -An -tx1 | tr -d '[:space:]' > "$tmp"
    test "$(wc -c < "$tmp")" -eq 64
  fi
  chmod 444 "$tmp"
  mv "$tmp" "$1"
}
generate /run/secrets/app_password hex
generate /run/dbinit/db_password hex
generate /run/initial/mail_key binary
generate /run/initial/setup_code hex
