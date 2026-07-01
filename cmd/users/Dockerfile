FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/service ./cmd/users

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
COPY --from=builder /bin/service /bin/service
COPY config/ /app/config/
COPY db/migrations/users/ /app/db/migrations/users/
WORKDIR /app
CMD ["/bin/service"]
