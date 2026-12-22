# 2. เตรียม GitHub และ Docker Hub

GitHub เก็บโค้ด ส่วน Docker Hub เก็บ image ขั้นนี้จะลอง push โค้ด แล้วสร้าง token ให้ Jenkins ใช้เข้าทั้งสองที่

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

Repo ของเราเป็น Private Jenkins จึงต้องมี token ถึงจะดึงโค้ดได้

1. ใน GitHub กดรูปโปรไฟล์ > **Settings** > **Developer settings** > **Personal access tokens** > **Fine-grained tokens** > **Generate new token**
2. กรอกครึ่งบนของฟอร์ม

   ![ครึ่งบนของฟอร์มสร้าง token: ชื่อ, Resource owner และวันหมดอายุ](images/github-token-1.png)

   | เลข | ช่อง | ค่า |
   | --- | --- | --- |
   | 1 | Token name | `jenkins-tutorial` |
   | 2 | Resource owner | บัญชีของตัวเอง |
   | 3 | Expiration | 30 days |

3. เลื่อนลงมากรอกครึ่งล่าง

   ![ครึ่งล่างของฟอร์มสร้าง token: Repository access และ Permissions](images/github-token-2.png)

   | เลข | ทำอะไร |
   | --- | --- |
   | 4 | เลือก **Only select repositories** |
   | 5 | กด **Select repositories** แล้วเลือก `Jenkins-Tutorial` ของตัวเอง |
   | 6 | กด **Add permissions** แล้วติ๊ก **Contents** |
   | 7 | ตรวจว่า Contents เป็น **Read-only** |
   | 8 | กด **Generate token** |

   **Metadata** ถูกเพิ่มให้เอง ไม่ต้องแก้

4. คัดลอก token เก็บไว้ชั่วคราว จะใช้ในขั้นที่ 3

ให้สิทธิ์แค่ Read-only เพราะ Jenkins แค่ดึงโค้ด ไม่ต้องแก้

## 2.3 สร้าง repository บน Docker Hub

1. เข้า <https://hub.docker.com> แล้วไปที่ **My Hub** > **Repositories** > **Create repository**
2. สร้าง 2 repository ชื่อต้องตรงกับใน [Jenkinsfile](../Jenkinsfile):
   - `jenkins-tutorial-backend`
   - `jenkins-tutorial-frontend`
3. เลือก **Public** ทั้งสองอัน เพราะ Docker Hub แบบฟรีมี private repository ได้แค่ 1 อัน

> ใช้ Public ได้เฉพาะตอนฝึก เพราะโค้ดนี้เป็นตัวอย่าง โปรเจกต์จริงต้องเก็บ image แบบ Private ดูวิธีใน[ขั้นที่ 6](6-real-project.md)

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

> ภาพนี้เป็นภาพวาดจำลอง หน้าจริงอาจจัดวางต่างออกไป แต่ชื่อช่องตรงกับเอกสารของ Docker

ต้องเลือก **Repo Read & Write** ถ้าเลือกแบบ read-only stage Push จะไม่ผ่าน

> **ห้ามใส่ token ในโค้ดหรือ commit ขึ้น GitHub** ให้เก็บใน Jenkins เท่านั้น ถ้าเผลอหลุดออกไป ให้ลบ token นั้นแล้วสร้างใหม่

ถัดไป: [3. ติดตั้ง Jenkins](3-jenkins-setup.md)
