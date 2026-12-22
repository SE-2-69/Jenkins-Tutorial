# 0. สร้าง repo ของตัวเอง

Repo ของรายวิชาเป็นต้นฉบับ นักศึกษาต้องสร้าง repo ของตัวเองจากต้นฉบับก่อน แล้วใช้ repo นั้นทำทุกขั้นตอน

![สร้าง repo ของเราจาก template แล้ว clone มาแก้ ส่วน Jenkins ดึงโค้ดจาก repo ของเรา](images/own-repo.svg)

## 0.1 สร้าง repo จาก template

1. Login GitHub แล้วเปิด <https://github.com/SE-2-69/Jenkins-Tutorial>
2. กด **Use this template** > **Create a new repository**

   ![กด Use this template แล้วเลือก Create a new repository](images/github-use-template.png)

3. กรอกตามเลขในภาพ แล้วกด **Create repository**

   ![หน้า Create a new repository บน GitHub](images/github-new-repo.png)

   | เลข | ช่อง | ค่า |
   | --- | --- | --- |
   | 1 | Owner | บัญชีของตัวเอง ไม่ใช่ `SE-2-69` |
   | 2 | Repository name | `Jenkins-Tutorial` |
   | 3 | Choose visibility | **Private** เพราะโปรเจกต์จริงเป็น Private จะได้ฝึกให้ Jenkins เข้า repo ด้วย token |

   **Include all branches** ปล่อยเป็น Off ตามเดิม

ถ้าเปิดลิงก์แล้วเจอหน้า 404 แปลว่าบัญชีนี้ยังไม่มีสิทธิ์เข้า repo ของรายวิชา ให้แจ้งผู้สอน

## 0.2 Clone ลงเครื่อง

แก้ `<username>` เป็นชื่อบัญชี GitHub ของตัวเองก่อนรัน:

```bash
git clone https://github.com/<username>/Jenkins-Tutorial.git
```

```bash
cd Jenkins-Tutorial
```

คำสั่งทั้งหมดใน tutorial นี้ให้รันจากโฟลเดอร์นี้

## 0.3 ตรวจว่าใช้ repo ถูกตัว

```bash
git remote -v
```

ต้องเห็นชื่อบัญชีของตัวเองใน URL ถ้าเห็น `SE-2-69` แปลว่า clone repo ของรายวิชามา ให้แก้ด้วยคำสั่งนี้:

```bash
git remote set-url origin https://github.com/<username>/Jenkins-Tutorial.git
```

## ใช้ของตัวเองทุกอย่าง

| สิ่งที่ใช้ | ต้องเป็นของใคร | ใช้ในขั้นที่ |
| --- | --- | --- |
| GitHub repository และ token | ของตัวเอง | 0 และ 2 |
| Docker Hub repository และ token | ของตัวเอง | 2 |
| Jenkins | รันในเครื่องตัวเอง | 3 |
| Repository URL ใน Jenkins | URL ของ repo ตัวเอง | 4 |

ไม่ต้องแก้ `Jenkinsfile` เพราะชื่อบัญชี Docker Hub มาจากรหัสที่เก็บใน Jenkins ของแต่ละคน

ถัดไป: [1. รันแอปด้วย Docker](1-docker.md)
