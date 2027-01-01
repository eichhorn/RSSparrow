#!/bin/sh
set -eu
umask 077
mkdir -p secrets
chmod 700 secrets
for name in db_password app_password setup_code; do
  file=secrets/$name
  if [ ! -e "$file" ]; then
    tmp=$(mktemp secrets/.initial.XXXXXX)
    openssl rand -hex 32 | tr -d '[:space:]' > "$tmp"
    test "$(wc -c < "$tmp")" -eq 64
    # Bind-mounted files must be readable by both container UIDs.
    chmod 444 "$tmp"
    mv "$tmp" "$file"
  fi
  test -s "$file"
done
test "$(tr -d '[:space:]' < secrets/setup_code | wc -c)" -ge 24 || {
  echo "Invalid setup code. Check secrets/setup_code." >&2
  exit 1
}

# Only the API mounts these files. The containing directory is owner-only.
if [ -e secrets/mail_key ]; then
 test "$(wc -c < secrets/mail_key)" -eq 32
 if [ ! -e secrets/app_encryption_key ]; then
  ln secrets/mail_key secrets/app_encryption_key
 fi
 cmp -s secrets/mail_key secrets/app_encryption_key || { echo "Conflicting encryption keys" >&2; exit 1; }
fi
if [ ! -e secrets/app_encryption_key ]; then
 tmp=$(mktemp secrets/.key.XXXXXX)
 openssl rand -base64 32 | tr -d '\n' > "$tmp"
 test "$(wc -c < "$tmp")" -eq 44
 chmod 444 "$tmp"
 mv "$tmp" secrets/app_encryption_key
fi
key=secrets/app_encryption_key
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
if [ ! -e secrets/smtp_password ]; then
 (set -C; : > secrets/smtp_password)
 chmod 444 secrets/smtp_password
fi
