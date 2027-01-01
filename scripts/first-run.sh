#!/bin/sh
set -eu
umask 077
# Each volume is mounted only by the services that need it.
generate() {
  test ! -f "$1" || { test -s "$1"; return; }
  tmp=$(mktemp "$1.XXXXXX")
  if [ "$2" = base64 ]; then
    head -c 32 /dev/urandom | base64 | tr -d '\n' > "$tmp"
    test "$(wc -c < "$tmp")" -eq 44
  else
    head -c 32 /dev/urandom | od -An -tx1 | tr -d '[:space:]' > "$tmp"
    test "$(wc -c < "$tmp")" -eq 64
  fi
  chmod 444 "$tmp"
  mv "$tmp" "$1"
}
generate /run/secrets/app_password hex
generate /run/dbinit/db_password hex
if [ -e /run/initial/mail_key ]; then
  test "$(wc -c < /run/initial/mail_key)" -eq 32
  test -e /run/initial/app_encryption_key || ln /run/initial/mail_key /run/initial/app_encryption_key
  cmp -s /run/initial/mail_key /run/initial/app_encryption_key
fi
generate /run/initial/app_encryption_key base64
key=/run/initial/app_encryption_key
if [ "$(wc -c < "$key")" -ne 32 ]; then
  # Accept one canonical, padded Base64 line with optional LF or CRLF.
  LC_ALL=C awk -v bytes="$(wc -c < "$key")" '
    NR != 1 { exit 1 }
    bytes == 46 { sub(/\r$/, "") }
    length != 44 || /[^A-Za-z0-9+\/=]/ || index($0,"=") != 44 { exit 1 }
    substr($0,43,1) !~ /[AEIMQUYcgkosw048]/ { exit 1 }
    END { if (NR != 1) exit 1 }
  ' "$key" || { echo "Invalid application encryption key" >&2; exit 1; }
fi
generate /run/initial/setup_code hex
