FROM golang:1.26.2-alpine

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build -o caption-validator main.go

CMD ["./caption-validator"]
