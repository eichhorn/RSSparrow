#!/bin/sh
set -eu
out=internal/web/static/notices.txt
printf 'RSSparrow · Third-party notices

' > "$out"
include(){
 printf '
===== %s =====
' "$1" >> "$out"
 found=0
 for f in "$2"/LICENSE* "$2"/LICENCE* "$2"/COPYING* "$2"/NOTICE* "$2"/PATENTS; do
  if [ -f "$f" ]; then sed 's/[[:blank:]]*$//' "$f" >> "$out";printf '
' >> "$out";found=1;fi
 done
 if [ "$found" = 0 ];then echo "Missing license: $1";return 1;fi
}
include "Go $(go env GOVERSION) · https://go.dev" "$(go env GOROOT)"
go mod download
modules=$(go list -mod=readonly -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/rssparrow)
printf '%s\n' "$modules" | LC_ALL=C sort -u | while read -r name ver dir; do
 [ -n "$dir" ] || continue
 include "$name $ver · https://pkg.go.dev/$name@$ver" "$dir"
done
printf '
===== Mozilla CA certificates =====
https://www.mozilla.org/en-US/about/governance/policies/security-group/certs/
https://www.mozilla.org/MPL/2.0/
' >> "$out"
