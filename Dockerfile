FROM golang:1.27.4-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY web ./web

RUN go test ./...
RUN mkdir -p /out && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gigflow ./cmd/api

FROM scratch

WORKDIR /app

COPY --from=build /out/gigflow /gigflow
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY web/templates ./web/templates
COPY web/static ./web/static

ENV APP_ENV=production
ENV PORT=8080

EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/gigflow"]
