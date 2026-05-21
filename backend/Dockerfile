FROM golang:alpine

WORKDIR /app
COPY . .
RUN go build -o backend ./cmd/api

EXPOSE 9090

CMD ["./backend"]