FROM golang:1.25

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o /device-service

EXPOSE 8082

CMD ["/device-service"]
