FROM golang:1.25.1

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /InvoiceMS

EXPOSE 8383

CMD ["/InvoiceMS"]
