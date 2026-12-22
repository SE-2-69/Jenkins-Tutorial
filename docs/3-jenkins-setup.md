# 3. ติดตั้ง Jenkins

เราจะรัน Jenkins ใน Docker เช่นกัน

![Jenkins ใน container สั่งงาน Docker ของเครื่องผ่าน docker.sock](images/docker-socket.svg)

[jenkins/Dockerfile](../jenkins/Dockerfile) เพิ่มคำสั่ง `docker` เข้าไปใน image ของ Jenkins ส่วน [jenkins/compose.yaml](../jenkins/compose.yaml) ต่อ `docker.sock` ให้ Jenkins สั่งงาน Docker ของเครื่องเราได้

> การตั้งค่านี้ทำให้ Jenkins ควบคุม Docker ของเครื่องได้ทั้งหมด เหมาะกับเครื่องที่ใช้ฝึก อย่าเปิด port 8080 ให้คนภายนอกเข้าถึง

## 3.1 เปิด Jenkins

```bash
docker compose -f jenkins/compose.yaml up -d --build
```

รอประมาณ 1 นาทีหลังคำสั่งเสร็จ แล้วเปิด <http://localhost:8080>

## 3.2 ปลดล็อก

![หน้า Unlock Jenkins](images/jenkins-unlock.png)

ดูรหัสผ่านเริ่มต้นด้วยคำสั่งนี้ แล้ววางในช่อง **Administrator password** และกด **Continue**:

```bash
docker exec jenkins cat /var/jenkins_home/secrets/initialAdminPassword
```

ถ้าไม่เจอหน้านี้แต่เจอหน้า login แปลว่าเครื่องนี้เคยตั้งค่า Jenkins ไว้แล้ว ดู[วิธีแก้](troubleshooting.md#เปิด-jenkins-แล้วเจอหน้า-login-แทนหน้า-unlock)

## 3.3 ติดตั้ง plugin

กด **Install suggested plugins**

![หน้าเลือกติดตั้ง plugin](images/jenkins-plugins.png)

รอจนครบ ใช้เวลาหลายนาทีขึ้นกับความเร็วเน็ต plugin ชุดนี้มีทุกอย่างที่ tutorial ต้องใช้

![หน้ากำลังติดตั้ง plugin](images/jenkins-installing.png)

## 3.4 สร้างผู้ใช้

กรอกข้อมูลแล้วกด **Save and Continue** จำ username และ password ไว้ใช้ login ครั้งต่อไป

![หน้าสร้าง admin](images/jenkins-admin.png)

หน้า **Instance Configuration** ใช้ค่า `http://localhost:8080/` ตามเดิม กด **Save and Finish** แล้วกด **Start using Jenkins**

## 3.5 เก็บรหัสผ่านใน Jenkins

Jenkinsfile อ้างถึงรหัสผ่านด้วย **ID** ไม่ได้เขียนรหัสจริงไว้ ต้องสร้างรายการต่อไปนี้ โดย ID ต้องสะกดตรงทุกตัว

| ID | ชนิด | Username | Password / Secret |
| --- | --- | --- | --- |
| `dockerhub` | Username with password | ชื่อบัญชี Docker Hub | token จากข้อ 2.4 |
| `github` (เฉพาะ repository แบบ Private) | Username with password | ชื่อบัญชี GitHub | token จากข้อ 2.2 |
| `db-password` | Secret text | ไม่มี | รหัสผ่านฐานข้อมูลที่ตั้งเอง |

ทำซ้ำทีละรายการ:

1. กดรูปเฟือง (Manage Jenkins) มุมขวาบน > **Credentials** > **Add Credentials** ถ้าถามว่าจะเก็บที่ไหน เลือก **System** และ **Global**
2. เลือกชนิด แล้วกด **Next**

   ![หน้าเลือกชนิด credential](images/jenkins-cred-types.png)

3. กรอกข้อมูล แล้วกด **Create**

   ![กรอก credential ของ Docker Hub](images/jenkins-cred-dockerhub.png)

`db-password` เลือกชนิด **Secret text** และใช้เฉพาะ **ตัวอักษรภาษาอังกฤษกับตัวเลข** เพราะรหัสนี้ถูกใส่ใน URL ของฐานข้อมูล อักขระอย่าง `@` หรือ `/` จะทำให้ต่อฐานข้อมูลไม่ได้

![กรอก credential ของฐานข้อมูล](images/jenkins-cred-db.png)

เมื่อครบแล้วจะเห็นแบบนี้:

![รายการ credential ทั้งสาม](images/jenkins-credentials.png)

ถัดไป: [4. สร้างและรัน pipeline](4-pipeline.md)
