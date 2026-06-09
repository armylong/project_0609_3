FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o voting-system main.go

FROM alpine:3.18
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/voting-system .
COPY --from=builder /app/config.yaml .
RUN mkdir -p data
EXPOSE 8082
CMD ["./voting-system"]
