#!/bin/sh
set -eu
test "$#" -eq 2 || { echo "Usage: $0 login Admin|User" >&2; exit 1; }
trap 'stty echo </dev/tty' EXIT
trap 'exit 1' INT TERM
stty -echo </dev/tty
printf 'Password: ' >/dev/tty
IFS= read -r password </dev/tty
printf '\nConfirm: ' >/dev/tty
IFS= read -r repeat </dev/tty
printf '\n' >/dev/tty
test "$password" = "$repeat" || { echo "Passwords differ" >&2; exit 1; }
printf '%s\n' "$password" | docker compose exec -T api /rssparrow user "$1" "$2"
