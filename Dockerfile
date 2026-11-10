# syntax=docker/dockerfile:1

# 1) Panel de control (React) -> panel/dist
FROM node:22-alpine AS panel
WORKDIR /panel
COPY panel/package.json panel/package-lock.json ./
RUN npm ci
COPY panel/ ./
RUN npm run build

# 2) Backend en Go, con el panel embebido en el binario
FROM golang:1.27.3-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=panel /panel/dist ./panel/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# 3) Imagen final mínima
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata su-exec && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/server /app/server
COPY seed /app/seed
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
ENV UPLOAD_DIR=/data/uploads SEED_FILE=/app/seed/informatica.json UPLOADS_SEED_DIR=/app/seed/uploads PORT=8080
RUN mkdir -p /data/uploads && chown -R app /data /app && chmod +x /app/docker-entrypoint.sh
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- "http://127.0.0.1:${PORT:-8080}/health" || exit 1
# El entrypoint arranca como root solo para dar permisos al volumen de datos y enseguida baja a «app» (su-exec).
ENTRYPOINT ["/app/docker-entrypoint.sh"]
