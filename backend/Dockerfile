# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=docker
RUN go build -ldflags "-s -w -X sevinde/internal/server.Version=${VERSION}" -o /out/server ./cmd/server \
 && go build -ldflags "-s -w" -o /out/seed ./cmd/seed

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 sevinde
WORKDIR /app
COPY --from=build /out/server /out/seed /app/
RUN mkdir -p /app/data/uploads && chown -R sevinde /app/data
USER sevinde
ENV PORT=8080 DB_DRIVER=sqlite DB_DSN=/app/data/sevinde.db UPLOAD_DIR=/app/data/uploads
VOLUME ["/app/data"]
EXPOSE 8080
CMD ["/app/server"]
