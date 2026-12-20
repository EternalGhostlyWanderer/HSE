FROM golang:1.23.12-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
FROM source AS tests
CMD ["go","test","-count=1","-v","./..."]
FROM source AS build
ARG SERVICE
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /service ./cmd/${SERVICE}
FROM alpine:3.21
COPY --from=build /service /service
USER 65534:65534
ENTRYPOINT ["/service"]
