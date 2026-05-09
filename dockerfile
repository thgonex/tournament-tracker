FROM golang:1.25.8-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /app/logs

RUN go build -o main ./cmd/app/main.go

CMD ["./main"]