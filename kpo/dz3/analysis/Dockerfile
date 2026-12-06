# File Analysis Service. Контекст сборки — корень проекта: нужны go.mod, go.sum и общий код platform/.
FROM golang:1.21-alpine AS build
# Собираем ровно той версией Go, что указана в go.mod, без скачивания других тулчейнов.
ENV GOTOOLCHAIN=local CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/service ./analysis

# Маленький образ без компилятора; wget нужен только для healthcheck.
FROM alpine:3.20
RUN adduser -D -u 10001 app
USER app
COPY --from=build /out/service /usr/local/bin/service
ENV ADDR=:8082
EXPOSE 8082
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8082/health > /dev/null || exit 1
ENTRYPOINT ["service"]
