# ============================================================
# Backend: Go + PostgreSQL
# รูปแบบ: multi-stage build
#   base  : ดาวน์โหลด module + copy โค้ด
#   test  : รัน go vet + go test (Jenkins ใช้ขั้นนี้ใน stage "Test")
#   build : compile เป็นไฟล์โปรแกรมไฟล์เดียว
#   (ไม่มีชื่อ) : image สุดท้าย มีแค่ไฟล์โปรแกรม
# ============================================================
FROM golang:1.26-alpine AS base
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# ---------- test: docker build --target test ----------
FROM base AS test
RUN go vet ./... && go test -v ./...

# ---------- build ----------
FROM base AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# ---------- image สุดท้าย (ที่ push และรันบน server) ----------
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENV PORT=8000
EXPOSE 8000
ENTRYPOINT ["/app"]
