# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app

ADD . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags '-w' -o server ./cli/main.go
RUN chmod +x server

# Run stage
FROM alpine:3.18
WORKDIR /app

COPY --from=builder /app/server /app/server
ENV TZ=Asia/Bangkok

CMD [ "/app/server","start" ]