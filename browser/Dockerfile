FROM node:24-alpine
RUN apk add --no-cache chromium font-noto ca-certificates && mkdir /ipc && chown 65532:65532 /ipc
WORKDIR /app
COPY package*.json ./
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund && npm cache clean --force
COPY service.mjs health.mjs ./
USER 65532:65532
ENV HOME=/tmp
CMD ["node","service.mjs"]
