# Build stage
FROM golang:1.24.1-alpine AS builder

WORKDIR /app

# จัดการ dependency ก่อน
COPY go.mod go.sum ./
RUN go mod download

# Copy ส่วนที่จำเป็น
COPY . .

# สร้าง binary ไฟล์
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o server ./cli/main.go

# Run stage
FROM alpine:3.18

WORKDIR /app

# ตั้ง Timezone
ENV TZ=Asia/Bangkok

# คัดลอก binary ไฟล์จาก builder stage
COPY --from=builder /app/server .

EXPOSE 3000

# สั่งรันแอป
CMD ["/app/server", "start"]
