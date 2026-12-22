// ============================================================
// Jenkins Pipeline: Next.js + Go + PostgreSQL
// Checkout → Test → Build → Push (Docker Hub) → Deploy (docker compose)
// ============================================================
pipeline {
    agent any

    options {
        skipDefaultCheckout(true)      // ทำ checkout เองใน stage แรก จะได้เห็นเป็น stage
        disableConcurrentBuilds()      // ไม่ให้ 2 build deploy ทับกัน
        timestamps()                   // แสดงเวลาหน้าแต่ละบรรทัดของ log
    }

    triggers {
        pollSCM('H/2 * * * *')         // ตรวจ GitHub ทุก ~2 นาที มี commit ใหม่ก็ build เอง
    }

    environment {
        // credential ที่สร้างไว้ใน Jenkins (Manage Jenkins > Credentials)
        DOCKERHUB   = credentials('dockerhub')     // ได้ DOCKERHUB_USR และ DOCKERHUB_PSW
        DB_PASSWORD = credentials('db-password')
        IMAGE_TAG   = "${env.BUILD_NUMBER}"        // ใช้เลข build เป็น tag ของ image
        BACKEND_REPO  = 'jenkins-tutorial-backend'      // ชื่อ repository บน Docker Hub
        FRONTEND_REPO = 'jenkins-tutorial-frontend'
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
                sh 'git log -1 --oneline'
            }
        }

        // --output type=cacheonly = รัน test อย่างเดียว ไม่ต้องบันทึก image ออกมา (เร็วขึ้นมาก)
        stage('Test') {
            parallel {
                stage('Backend (go test)') {
                    steps {
                        sh 'docker build --target test --output type=cacheonly backend'
                    }
                }
                stage('Frontend (lint)') {
                    steps {
                        sh 'docker build --target test --output type=cacheonly frontend'
                    }
                }
            }
        }

        stage('Build') {
            steps {
                sh 'docker build -t "$DOCKERHUB_USR/$BACKEND_REPO:$IMAGE_TAG"  -t "$DOCKERHUB_USR/$BACKEND_REPO:latest"  backend'
                sh 'docker build -t "$DOCKERHUB_USR/$FRONTEND_REPO:$IMAGE_TAG" -t "$DOCKERHUB_USR/$FRONTEND_REPO:latest" frontend'
            }
        }

        stage('Push') {
            steps {
                // ใช้ single quote เพื่อให้ shell เป็นคนแทนค่า รหัสผ่านจะไม่ไปโผล่ใน log
                sh 'echo "$DOCKERHUB_PSW" | docker login -u "$DOCKERHUB_USR" --password-stdin'
                sh 'docker push "$DOCKERHUB_USR/$BACKEND_REPO:$IMAGE_TAG"  && docker push "$DOCKERHUB_USR/$BACKEND_REPO:latest"'
                sh 'docker push "$DOCKERHUB_USR/$FRONTEND_REPO:$IMAGE_TAG" && docker push "$DOCKERHUB_USR/$FRONTEND_REPO:latest"'
            }
        }

        stage('Deploy') {
            steps {
                sh 'docker compose -p jenkins-tutorial -f deploy/compose.yaml pull'
                sh 'docker compose -p jenkins-tutorial -f deploy/compose.yaml up -d'
                // ตรวจว่า backend ตัวใหม่ตอบได้ (เรียกผ่าน network ของ compose)
                sh '''
                  docker run --rm --network jenkins-tutorial_default curlimages/curl:8.11.1 \
                    -fsS --retry 15 --retry-connrefused --retry-delay 2 http://backend:8000/api/health
                '''
            }
        }
    }

    post {
        always {
            sh 'docker logout || true'
        }
        success {
            echo "Deploy สำเร็จ: เปิด http://localhost:3000 (image tag ${IMAGE_TAG})"
        }
        failure {
            echo 'Pipeline ไม่ผ่าน: เปิด stage ที่เป็นสีแดงแล้วอ่าน log'
        }
    }
}
