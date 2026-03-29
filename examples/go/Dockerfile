FROM golang:1.22-alpine AS builder

RUN echo 'package main; import "fmt"; func main() { fmt.Println("hello") }' > /main.go
RUN go build -o /app /main.go

FROM alpine:3.19
COPY --from=builder /app /app
CMD ["/app"]
