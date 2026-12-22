# ปัญหาที่พบบ่อย

เริ่มจากเปิด build ที่เป็นสีแดง กด stage ที่ไม่ผ่าน แล้วอ่านบรรทัดท้าย ๆ ของ log

| ข้อความหรืออาการ | สาเหตุ | วิธีแก้ |
| --- | --- | --- |
| `Cannot connect to the Docker daemon` | Docker Desktop ยังไม่เปิด | เปิด Docker Desktop แล้วลองใหม่ |
| `port is already allocated` | port 3000, 8000 หรือ 8080 ถูกใช้อยู่ | ถ้าเป็น 3000 หรือ 8000 รัน `docker compose down` เพื่อปิดแอปจากขั้นที่ 1 |
| `Permission to SE-2-69/... denied` หรือ `403` ตอน `git push` | กำลัง push ไป repo ของรายวิชา หรือ login ผิดบัญชี | ทำข้อ 0.3 ในขั้นที่ 0 |
| `Couldn't find any revision to build` | ชื่อ branch ไม่ตรง | แก้ Branch Specifier เป็น `*/main` |
| `Authentication failed` หรือ `Repository not found` ตอน Checkout | token ของ GitHub ผิด หมดอายุ หรือไม่มีสิทธิ์ใน repository นี้ | ตรวจข้อ 2.2 แล้วแก้ credential `github` ถ้า repo อยู่ใน organization ให้ดูว่า token ได้รับอนุมัติแล้ว (ข้อ 6.1) |
| `Could not find credentials entry with ID` | ID ของ credential สะกดไม่ตรง | ต้องเป็น `dockerhub` และ `db-password` |
| `unauthorized` ตอน login | token ของ Docker Hub ผิดหรือหมดอายุ | สร้าง token ใหม่ แล้วแก้ credential `dockerhub` |
| `denied` หรือ `insufficient scopes` ตอน push | token เป็นแบบ read-only หรือชื่อบัญชีผิด | สร้าง token แบบ **Repo Read & Write** |
| push แล้ว Jenkins ไม่ build เอง | Repository URL ใน job เป็นของรายวิชา | กด **Configure** ใน job แล้วเปลี่ยนเป็น URL ของ repo ตัวเอง |
| push แล้ว Jenkins ไม่ build เอง (URL ถูกแล้ว) | ยังไม่เคยกด Build Now หรือยังไม่ถึงรอบตรวจ | กด Build Now หนึ่งครั้ง แล้วดู **Git Polling Log** ในหน้า job |
| `container name "/jenkins" is already in use` | มี container ชื่อ `jenkins` อยู่แล้วในเครื่อง | แก้ `container_name` ใน `jenkins/compose.yaml` เป็นชื่ออื่น แล้วใช้ชื่อนั้นในคำสั่ง `docker exec` |
| ดาวน์โหลด image หรือ plugin ค้างนาน | เน็ตหลุดระหว่างดาวน์โหลด | กด `Ctrl+C` แล้วรันคำสั่งเดิมอีกครั้ง |

## `password authentication failed` ใน log ของ backend

ดู log ด้วยคำสั่งนี้:

```bash
docker logs jenkins-tutorial-backend-1
```

PostgreSQL ตั้งรหัสผ่านเฉพาะครั้งแรกที่สร้าง volume ถ้าเปลี่ยน credential `db-password` ทีหลัง รหัสในฐานข้อมูลจะยังเป็นตัวเดิม ให้แก้ credential กลับเป็นรหัสเดิม

## เปิด Jenkins แล้วเจอหน้า login แทนหน้า Unlock

เครื่องนี้เคยตั้งค่า Jenkins ของ tutorial นี้ไว้แล้ว (อยู่ใน volume `tutorial-jenkins_jenkins_home`) ให้ login ด้วยบัญชีที่เคยสร้าง

ถ้าจำรหัสไม่ได้และ**แน่ใจว่าไม่ต้องใช้ข้อมูลเดิม** ลบแล้วเริ่มใหม่ได้ คำสั่งนี้ลบ job, credential และประวัติ build ทั้งหมด และกู้คืนไม่ได้:

```bash
docker compose -f jenkins/compose.yaml down -v
```

จากนั้นกลับไปทำข้อ [3.1](3-jenkins-setup.md#31-เปิด-jenkins)
