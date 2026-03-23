FROM golang:1.24.5-alpine

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /usr/local/bin/rate-limiter ./cmd/api

EXPOSE 8080

CMD ["rate-limiter"]
