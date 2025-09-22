# syntax=docker/dockerfile:1

FROM golang:1.24.4 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

RUN go build -ldflags="-s -w" -o main .

FROM gcr.io/distroless/static-debian12
WORKDIR /app

COPY --from=builder /app/main ./main
COPY --from=builder /app/config*.yaml ./
COPY --from=builder /app/script/templates ./script/templates
COPY --from=builder /app/app/locales ./app/locales
COPY --from=builder /app/app/shared/mail/templates ./shared/mail/templates

ENV APP_ENV=dev
USER nonroot:nonroot
ENTRYPOINT ["./main"]
