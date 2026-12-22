# 5. ฝึกแก้โค้ดแล้วให้ Jenkins deploy

ตอนนี้ไม่ต้องกด Build Now แล้ว แค่ push โค้ด แล้วรอประมาณ 2 นาที

## แบบฝึกหัด 1: เปลี่ยนข้อความบนหน้าเว็บ

1. เปิด [frontend/app/page.tsx](../frontend/app/page.tsx) แก้บรรทัดนี้:

   ```tsx
   <p className="sub">Next.js + Go + PostgreSQL</p>
   ```

   เป็น

   ```tsx
   <p className="sub">Next.js + Go + PostgreSQL (deploy โดย Jenkins)</p>
   ```

2. ส่งขึ้น GitHub:

   ```bash
   git commit -am "update subtitle"
   ```

   ```bash
   git push
   ```

3. เปิดหน้า job รอ build ใหม่ขึ้นเอง เมื่อเสร็จให้ refresh <http://localhost:3000>

![หน้าเว็บหลัง deploy ใหม่ ข้อความเปลี่ยนแล้วและรายการเดิมยังอยู่](images/app-deployed.png)

ข้อความเปลี่ยน แต่รายการที่เคยเพิ่มยังอยู่ เพราะข้อมูลอยู่ใน volume ไม่ได้อยู่ใน container

## แบบฝึกหัด 2: ทำให้ test พัง

1. เปิด [backend/server.go](../backend/server.go) แก้ `const maxNameLength = 100` เป็น `50`
2. commit และ push เหมือนเดิม
3. รอ build ใหม่ จะได้สีแดงที่ **Backend (go test)**:

![stage Backend (go test) ไม่ผ่าน ส่วน Build, Push, Deploy ถูกข้าม](images/jenkins-stages-fail.png)

สังเกต 2 อย่าง:

- **Build, Push และ Deploy ถูกข้าม** โค้ดที่พังจึงไม่ถูก deploy
- <http://localhost:3000> ยังใช้ได้ เพราะ version เดิมยังรันอยู่

แก้กลับเป็น `100` แล้ว push อีกครั้ง build ถัดไปต้องกลับมาเขียว

## แบบฝึกหัด 3: ย้อนกลับไป version เก่า

ทุก build มี tag ของตัวเอง จึงกลับไปใช้ image เก่าได้โดยไม่ต้อง build ใหม่ ตัวอย่างนี้กลับไป build 1 (แก้ค่า 2 ตัวแรกก่อนรัน):

```bash
DOCKERHUB_USR=your-username DB_PASSWORD=your-db-password IMAGE_TAG=1 docker compose -p jenkins-tutorial -f deploy/compose.yaml up -d
```

- คำสั่งนี้ใช้กับ terminal ของ Mac, Linux หรือ Git Bash
- `DB_PASSWORD` ต้องเป็นค่าเดียวกับ credential `db-password`
- push ครั้งต่อไป Jenkins จะ deploy version ใหม่ทับตามปกติ

## ทำความสะอาดเมื่อฝึกเสร็จ

ลบแอปที่ Jenkins deploy:

```bash
docker compose -p jenkins-tutorial down
```

ข้อมูลในฐานข้อมูลยังอยู่ใน volume

หยุด Jenkins (job และ credential ยังอยู่ เปิดใหม่ใช้ต่อได้):

```bash
docker compose -f jenkins/compose.yaml down
```

สุดท้าย ลบ token ที่ไม่ใช้แล้วใน GitHub และ Docker Hub

## เรียนต่อเรื่องอะไรดี

- ใช้ GitHub webhook แทน `pollSCM` เพื่อให้ build เริ่มทันทีที่ push (Jenkins ต้องมี URL ที่ GitHub เข้าถึงได้)
- ใช้ Multibranch Pipeline เพื่อ test ทุก branch และ pull request
- deploy ไป server จริงแทนเครื่องตัวเอง

ถัดไป: [6. นำไปใช้กับโปรเจกต์จริง](6-real-project.md)
