# หัดใช้ Jenkins ด้วย Next.js + Go + PostgreSQL

Tutorial นี้พาทำ CI/CD ตั้งแต่ต้นจนจบบนเครื่องตัวเอง เมื่อทำเสร็จ ทุกครั้งที่ `git push` Jenkins จะ test, build, ส่ง image ขึ้น Docker Hub และ deploy ให้เอง

![ภาพรวมของระบบ](docs/images/overview.svg)

| ส่วน | ใช้อะไร | อยู่ที่ไหน |
| --- | --- | --- |
| Frontend | Next.js | [frontend/](frontend/) |
| Backend | Go | [backend/](backend/) |
| Database | PostgreSQL (image `postgres:17-alpine`) | [compose.yaml](compose.yaml) |
| Pipeline | Jenkins | [Jenkinsfile](Jenkinsfile), [jenkins/](jenkins/) |
| ไฟล์สำหรับ deploy | Docker Compose | [deploy/compose.yaml](deploy/compose.yaml) |

## ทำตามลำดับนี้

อ่านแบบ PDF ไฟล์เดียวได้ที่ [docs/Jenkins-Tutorial.pdf](docs/Jenkins-Tutorial.pdf)

0. [สร้าง repo ของตัวเอง](docs/0-own-repo.md)
1. [รันแอปด้วย Docker](docs/1-docker.md)
2. [เตรียม GitHub และ Docker Hub](docs/2-github-dockerhub.md)
3. [ติดตั้ง Jenkins](docs/3-jenkins-setup.md)
4. [สร้างและรัน pipeline](docs/4-pipeline.md)
5. [ฝึกแก้โค้ดแล้วให้ Jenkins deploy](docs/5-practice.md)
6. [นำไปใช้กับโปรเจกต์จริง](docs/6-real-project.md)

ติดปัญหาตรงไหน ดูที่ [ปัญหาที่พบบ่อย](docs/troubleshooting.md)

## สิ่งที่ต้องมีก่อนเริ่ม

- Docker Desktop (เปิดโปรแกรมไว้ด้วย)
- Git
- บัญชี GitHub และบัญชี Docker Hub
- port ที่ว่าง: `3000` (frontend), `8000` (backend), `8080` (Jenkins)

ไม่ต้องติดตั้ง Node.js, Go หรือ PostgreSQL ในเครื่อง เพราะทุกอย่างรันใน Docker

ตรวจว่า Docker พร้อมใช้:

```bash
docker version
```

ต้องเห็นทั้งหัวข้อ `Client` และ `Server` ถ้าไม่เห็น `Server` แปลว่ายังไม่ได้เปิด Docker Desktop
