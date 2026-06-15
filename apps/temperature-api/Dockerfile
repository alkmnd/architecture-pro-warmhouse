FROM golang:1.25-alpine

WORKDIR /app

COPY main.go .
COPY go.mod .

RUN go build -o /temperature-api

EXPOSE 8081

CMD ["/temperature-api"]