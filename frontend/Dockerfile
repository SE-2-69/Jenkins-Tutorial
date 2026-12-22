# ============================================================
# Frontend: Next.js (output: "standalone")
# รูปแบบ: multi-stage build
#   deps  : ติดตั้ง dependencies ตาม package-lock.json
#   test  : รัน lint + typecheck (Jenkins ใช้ขั้นนี้ใน stage "Test")
#   build : next build
#   (ไม่มีชื่อ) : image สุดท้าย มีแค่ผลลัพธ์ standalone
# ============================================================
FROM node:24-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

# ---------- test: docker build --target test ----------
FROM deps AS test
COPY . .
RUN npm run lint && npm run typecheck

# ---------- build ----------
FROM deps AS build
COPY . .
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build

# ---------- image สุดท้าย (ที่ push และรันบน server) ----------
FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    HOSTNAME=0.0.0.0 \
    PORT=3000
COPY --from=build /app/.next/standalone ./
COPY --from=build /app/.next/static ./.next/static
COPY --from=build /app/public ./public
USER node
EXPOSE 3000
# BACKEND_URL อ่านตอนรัน เช่น http://backend:8000
CMD ["node", "server.js"]
