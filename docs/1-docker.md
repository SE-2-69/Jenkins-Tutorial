# 1. รันแอปด้วย Docker

ก่อนให้ Jenkins ทำงานแทนเรา ต้องแน่ใจก่อนว่าแอปรันได้ด้วยมือ

## คำที่ต้องรู้

![ความสัมพันธ์ของ Dockerfile, image, container, Docker Hub และ volume](images/docker-concepts.svg)

| คำ | ความหมาย |
| --- | --- |
| Dockerfile | ไฟล์บอกขั้นตอนสร้าง image |
| Image | แพ็กเกจที่มีโปรแกรมและทุกอย่างที่ต้องใช้รัน |
| Container | image ที่กำลังรันอยู่ |
| Volume | ที่เก็บข้อมูลที่ยังอยู่แม้ลบ container |
| Docker Compose | สั่งเปิดหลาย container พร้อมกันจากไฟล์เดียว |

## 1.1 เปิดแอป

เปิด terminal ในโฟลเดอร์ที่ clone มาจาก[ขั้นที่ 0](0-own-repo.md) แล้วรัน:

```bash
docker compose up --build -d
```

ครั้งแรกใช้เวลาหลายนาที เพราะต้องดาวน์โหลด image พื้นฐาน

ตรวจสถานะ:

```bash
docker compose ps
```

ต้องเห็น 3 service และ `db` ต้องเป็น `healthy` (ภาพนี้เลือกแสดงเฉพาะบางคอลัมน์ให้อ่านง่าย):

![ผลของ docker compose ps มี backend, db และ frontend กำลังรัน](images/docker-compose-ps.png)

`0.0.0.0:3000->3000/tcp` แปลว่า port 3000 ของเครื่องเราต่อไปยัง port 3000 ใน container ส่วน `db` ไม่ได้เปิด port ออกมา จึงเรียกได้จาก container ในชุดเดียวกันเท่านั้น

## 1.2 ลองใช้แอป

เปิด <http://localhost:3000> แล้วเพิ่มรายการ

![หน้าเว็บของแอป มีช่องเพิ่มรายการและรายการที่เพิ่มแล้ว](images/app-local.png)

ตรวจ backend โดยตรง:

```bash
curl http://localhost:8000/api/health
```

ต้องได้ `{"status":"ok"}`

## 1.3 เข้าใจ Dockerfile

[backend/Dockerfile](../backend/Dockerfile) แบ่งเป็นหลายขั้น เรียกว่า multi-stage build:

![ขั้นตอนใน Dockerfile ของ backend](images/docker-multistage.svg)

- ขั้น `test` รันเฉพาะตอนสั่ง `--target test`
- image สุดท้ายมีแค่ไฟล์โปรแกรม ไม่มี source code หรือ compiler จึงมีขนาดเล็ก
- [frontend/Dockerfile](../frontend/Dockerfile) ใช้แนวคิดเดียวกัน

ลองรัน test ของ backend แบบเดียวกับที่ Jenkins จะรัน:

```bash
docker build --target test --output type=cacheonly backend
```

## 1.4 ปิดแอป

> **ต้องปิดก่อนไปขั้นถัดไป** เพราะแอปที่ Jenkins deploy ใช้ port 3000 และ 8000 เหมือนกัน

```bash
docker compose down
```

ข้อมูลยังอยู่ใน volume เปิดใหม่ก็ยังเห็นรายการเดิม

ถัดไป: [2. เตรียม GitHub และ Docker Hub](2-github-dockerhub.md)
