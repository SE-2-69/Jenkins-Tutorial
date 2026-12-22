# 6. นำไปใช้กับโปรเจกต์จริง

โปรเจกต์จริงเป็น Private ทั้งโค้ดบน GitHub และ image บน Docker Hub ขั้นตอนหลักเหมือนที่ฝึกมา ต่างกันตามหัวข้อด้านล่าง

## 6.1 ให้ Jenkins เข้า repo แบบ Private

ถ้า repo ของโปรเจกต์อยู่ใน **organization** ให้สร้าง token ของ GitHub ใหม่ตามข้อ 2.2 โดยเปลี่ยน 2 ช่อง:

| ช่อง | ค่า |
| --- | --- |
| Resource owner | organization ที่เป็นเจ้าของ repo |
| Repository access | Only select repositories > repo ของโปรเจกต์ |

- ค่าเริ่มต้นของ GitHub คือ**ผู้ดูแล organization ต้องอนุมัติ token ก่อน** ระหว่างรอ token จะเป็น `pending` และ Jenkins ยังดึงโค้ดไม่ได้ ให้แจ้งผู้สอน
- ถ้าหา organization ไม่เจอในช่อง Resource owner แปลว่ายังไม่ได้เป็นสมาชิก หรือ organization ไม่อนุญาต token แบบนี้ ให้แจ้งผู้สอน

ใส่ token ใหม่ใน Jenkins เป็น credential อีกตัว เช่น ID `github-project` แล้วเลือกตัวนี้ใน job ของโปรเจกต์

## 6.2 เก็บ image แบบ Private

Image มีโค้ดของเราอยู่ข้างใน ถ้า repository บน Docker Hub เป็น Public ใครก็ดึงไปได้ แม้โค้ดบน GitHub จะเป็น Private

Docker Hub แบบฟรีมี **private repository ได้ 1 อันต่อบัญชี** แต่แอปมี 2 image จึงเก็บรวมใน repository เดียว แล้วแยกด้วย tag:

```text
your-username/my-project:backend-7
your-username/my-project:frontend-7
```

1. ใน Docker Hub สร้าง repository ชื่อ `my-project` แล้วเลือก **Private**
2. ใน `Jenkinsfile` ส่วน `environment` ลบ `BACKEND_REPO` และ `FRONTEND_REPO` แล้วใส่:

   ```groovy
   IMAGE_REPO = 'my-project'
   ```

3. แก้คำสั่งใน stage Build:

   ```groovy
   sh 'docker build -t "$DOCKERHUB_USR/$IMAGE_REPO:backend-$IMAGE_TAG" backend'
   sh 'docker build -t "$DOCKERHUB_USR/$IMAGE_REPO:frontend-$IMAGE_TAG" frontend'
   ```

4. แก้คำสั่ง push ใน stage Push (เก็บบรรทัด `docker login` ไว้):

   ```groovy
   sh 'docker push "$DOCKERHUB_USR/$IMAGE_REPO:backend-$IMAGE_TAG"'
   sh 'docker push "$DOCKERHUB_USR/$IMAGE_REPO:frontend-$IMAGE_TAG"'
   ```

5. ใน `deploy/compose.yaml` แก้ `image` ของ backend และ frontend ตามลำดับ:

   ```yaml
   image: ${DOCKERHUB_USR}/my-project:backend-${IMAGE_TAG}
   ```

   ```yaml
   image: ${DOCKERHUB_USR}/my-project:frontend-${IMAGE_TAG}
   ```

Jenkins login Docker Hub ก่อน deploy อยู่แล้ว จึงดึง image แบบ Private ได้ แต่ถ้าสั่ง deploy เองจาก terminal ต้อง `docker login` ก่อน

## 6.3 เปลี่ยนชื่อไม่ให้ชนกับ tutorial

ใน stage Deploy ของ `Jenkinsfile`:

- `-p jenkins-tutorial` เปลี่ยนเป็น `-p my-project` (มี 2 ที่)
- `jenkins-tutorial_default` เปลี่ยนเป็น `my-project_default`

ถ้าแอปของ tutorial ยังรันอยู่ ให้ปิดก่อน เพราะใช้ port 3000 และ 8000 เหมือนกัน:

```bash
docker compose -p jenkins-tutorial down
```

## 6.4 ตรวจก่อน push

- ไม่มี token หรือรหัสผ่านในโค้ด แม้ repo จะเป็น Private เพราะเพื่อนร่วมทีมทุกคนเห็น และรหัสจะค้างในประวัติ commit
- ไฟล์ `.env` อยู่ใน `.gitignore`
- ตั้งวันหมดอายุให้ token และลบเมื่อจบโปรเจกต์
