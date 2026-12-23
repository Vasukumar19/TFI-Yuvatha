FROM golang:1.26-alpine AS builder
WORKDIR /app
RUN apk add --no-cache ca-certificates
ENV GODEBUG=http2client=0
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget
COPY --from=builder /bin/server /bin/server
EXPOSE 8080
CMD ["/bin/server"]