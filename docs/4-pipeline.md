# 4. สร้างและรัน pipeline

Pipeline คือลำดับงานที่ Jenkins ทำ เขียนไว้ใน [Jenkinsfile](../Jenkinsfile)

![ลำดับ stage: Checkout, Test, Build, Push, Deploy](images/pipeline.svg)

## 4.1 อ่าน Jenkinsfile

| ส่วน | ทำอะไร |
| --- | --- |
| `agent any` | รันบน Jenkins เครื่องไหนก็ได้ (เรามีเครื่องเดียว) |
| `triggers { pollSCM(...) }` | ตรวจ GitHub ทุกประมาณ 2 นาที มี commit ใหม่ก็เริ่ม build |
| `environment` | ดึง credential และตั้งชื่อ image โดยใช้เลข build เป็น tag |
| `stage('Checkout')` | ดึงโค้ดจาก GitHub |
| `stage('Test')` | รัน test ของ backend และ lint ของ frontend พร้อมกัน |
| `stage('Build')` | สร้าง image 2 ตัว |
| `stage('Push')` | login แล้วส่ง image ขึ้น Docker Hub |
| `stage('Deploy')` | เปิดแอปด้วย image ใหม่ แล้วเรียก `/api/health` เพื่อตรวจว่าใช้ได้จริง |
| `post` | งานหลังจบ เช่น logout และแสดงผลลัพธ์ |

## 4.2 สร้าง job

1. หน้าแรกของ Jenkins กด **New Item**
2. ใส่ชื่อ `jenkins-tutorial` เลือก **Pipeline** แล้วกด **OK**

   ![หน้า New Item](images/jenkins-new-item.png)

3. เลื่อนลงไปที่หัวข้อ **Pipeline** แล้วตั้งค่าดังนี้:

   | ช่อง | ค่า |
   | --- | --- |
   | Definition | **Pipeline script from SCM** |
   | SCM | **Git** |
   | Repository URL | URL ของ repo **ตัวเอง** เช่น `https://github.com/<username>/Jenkins-Tutorial.git` |
   | Credentials | เลือก `github` ที่สร้างไว้ (ถ้าเป็น Public เลือก **- none -**) |
   | Branch Specifier | `*/main` (ค่าเริ่มต้นคือ `*/master` **ต้องแก้**) |
   | Script Path | `Jenkinsfile` |

   ![ตั้งค่า Pipeline script from SCM](images/jenkins-job-scm.png)

   > ห้ามใส่ URL ของ repo รายวิชา (`SE-2-69`) เพราะ Jenkins จะไปดู repo นั้น แล้ว push ของเราจะไม่ทำให้เกิด build

4. กด **Save**

## 4.3 รันครั้งแรก

ตรวจก่อนว่าปิดแอปจากขั้นที่ 1 แล้ว (`docker compose down`)

กด **Build Now** ครั้งแรกต้องกดเอง หลังจากนั้น Jenkins จึงจะรู้จัก `pollSCM` และตรวจ GitHub ให้อัตโนมัติ

![หน้า job มีเมนู Build Now ทางซ้าย](images/jenkins-job.png)

กดเลข build เช่น **#1** ที่มุมซ้ายล่าง แล้วกด **Pipeline Overview** ถ้าผ่านหมดจะเป็นสีเขียวทุก stage:

![pipeline ที่ผ่านทุก stage](images/jenkins-stages-ok.png)

กดชื่อ stage ทางซ้ายเพื่อดู log ของ stage นั้น หรือกด **Console Output** ในหน้า build เพื่อดู log ทั้งหมด

## 4.4 ตรวจผลลัพธ์

1. เปิด <http://localhost:3000> ต้องเห็นแอป
2. ใน Docker Hub ทั้งสอง repository ต้องมี tag `1` และ `latest`
3. ดู container ที่ Jenkins เปิดไว้:

```bash
docker ps --filter name=jenkins-tutorial
```

ชื่อ image จะเป็น `ชื่อบัญชี/jenkins-tutorial-backend:1` คือมาจาก Docker Hub ไม่ได้ build จากโฟลเดอร์ในเครื่อง

ถัดไป: [5. ฝึกแก้โค้ดแล้วให้ Jenkins deploy](5-practice.md)
