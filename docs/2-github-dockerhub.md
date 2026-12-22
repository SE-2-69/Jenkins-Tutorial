# 2. เตรียม GitHub และ Docker Hub

GitHub เก็บโค้ด ส่วน Docker Hub เก็บ image ขั้นนี้จะลอง push โค้ด แล้วสร้าง token ให้ Jenkins ใช้เข้าทั้งสองที่

> ภาพหน้าเว็บ GitHub และ Docker Hub ในหน้านี้เป็นภาพวาดจำลอง หน้าจริงอาจจัดวางต่างออกไป แต่ชื่อช่องตรงกับเอกสารของทั้งสองเว็บ

## 2.1 ลอง push ขึ้น GitHub

![git add, git commit, git push ส่งโค้ดไป GitHub แล้ว Jenkins มาตรวจ](images/github-flow.svg)

Repo ของเรามีโค้ดครบแล้วจาก[ขั้นที่ 0](0-own-repo.md) ขั้นนี้แค่ตรวจว่า push ได้จริง โดยสร้าง commit เปล่าที่ไม่แก้ไฟล์ใด:

```bash
git commit --allow-empty -m "test push"
```

```bash
git push
```

- ถ้า Git ถามว่าเราเป็นใคร (`Please tell me who you are`) ให้ตั้งชื่อและอีเมลตามคำสั่งที่ Git แสดง แล้ว commit ใหม่
- ถ้าให้ login ให้ login ผ่านเบราว์เซอร์ GitHub ไม่รับรหัสผ่านบัญชีใน terminal

เปิด repo ของตัวเองบน GitHub ต้องเห็น commit `test push` และเห็น `Jenkinsfile` อยู่ที่ชั้นนอกสุด เพราะ Jenkins จะมาอ่านไฟล์นี้

## 2.2 สร้าง token ของ GitHub

**ข้ามได้ถ้า repository เป็น Public** ถ้าเป็น Private Jenkins ต้องมี token จึงจะดึงโค้ดได้

1. ใน GitHub กดรูปโปรไฟล์ > **Settings** > **Developer settings** > **Personal access tokens** > **Fine-grained tokens** > **Generate new token**
2. กรอกตามภาพ แล้วกด **Generate token**
3. คัดลอก token เก็บไว้ชั่วคราว จะใช้ในขั้นที่ 3

![ภาพจำลองหน้าสร้าง fine-grained token ของ GitHub](images/github-token.svg)

ให้สิทธิ์แค่ **Contents: Read-only** เพราะ Jenkins แค่ดึงโค้ด ไม่ต้องแก้

ที่ **Resource owner** เลือกบัญชีของตัวเอง

## 2.3 สร้าง repository บน Docker Hub

1. เข้า <https://hub.docker.com> แล้วไปที่ **My Hub** > **Repositories** > **Create repository**
2. สร้าง 2 repository ชื่อต้องตรงกับใน [Jenkinsfile](../Jenkinsfile):
   - `jenkins-tutorial-backend`
   - `jenkins-tutorial-frontend`

ชื่อ image เต็มจะเป็นแบบนี้:

```text
your-username/jenkins-tutorial-backend:7
└─ บัญชี ───┘ └─ repository ─────────┘ └ tag (เลข build ของ Jenkins)
```

## 2.4 สร้าง token ของ Docker Hub

1. เข้า <https://app.docker.com> กดรูปโปรไฟล์ > **Account settings** > **Personal access tokens** > **Generate new token**
2. กรอกตามภาพ แล้วกด **Generate**
3. คัดลอก token ทันที เพราะ Docker แสดงให้เห็นครั้งเดียว

![ภาพจำลองหน้าสร้าง token ของ Docker Hub](images/dockerhub-token.svg)

ต้องเลือก **Repo Read & Write** ถ้าเลือกแบบ read-only stage Push จะไม่ผ่าน

> **ห้ามใส่ token ในโค้ดหรือ commit ขึ้น GitHub** ให้เก็บใน Jenkins เท่านั้น ถ้าเผลอหลุดออกไป ให้ลบ token นั้นแล้วสร้างใหม่

ถัดไป: [3. ติดตั้ง Jenkins](3-jenkins-setup.md)
