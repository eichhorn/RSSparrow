# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY VERSION LICENSE ./
COPY cmd/ cmd/
COPY internal/ internal/
ARG TARGETARCH
ARG DEMO=false
RUN version="$(cat VERSION)" && \
    grep -Fq "const SourceVersion = \"${version}\"" internal/release/release.go && \
    cmp LICENSE internal/web/static/agpl.txt && \
    CGO_ENABLED=0 go test -mod=readonly ./... && \
    case "$DEMO" in true) echo "$version" | grep -Eq '^[0-9]+[.][0-9]+[.][0-9]+-dev[.][0-9]+$' && tags=demo ;; false) tags='' ;; *) exit 1 ;; esac && \
    CGO_ENABLED=0 GOARCH=$TARGETARCH go build -tags="$tags" -mod=readonly -trimpath -ldflags="-s -w" -o /out/rssparrow ./cmd/rssparrow

FROM postgres:18-alpine AS maintenance
COPY --from=build /out/rssparrow /rssparrow
RUN mkdir /backups /backup-key && chown 65532:65532 /backups /backup-key && chmod 700 /backups /backup-key
USER 65532:65532
ENTRYPOINT ["/rssparrow"]
CMD ["backup"]

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/rssparrow /rssparrow
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/rssparrow"]
CMD ["serve"]
