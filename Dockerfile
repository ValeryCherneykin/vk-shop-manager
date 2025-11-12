FROM golang:alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bot ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=build /app/bot /bot

ENTRYPOINT ["/bot"]
