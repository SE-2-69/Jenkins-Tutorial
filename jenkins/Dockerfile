# ============================================================
# Jenkins + Docker CLI
# Jenkins ใช้คำสั่ง docker ใน pipeline โดยสั่งงาน Docker ของเครื่องเรา
# ผ่าน /var/run/docker.sock (ดู jenkins/compose.yaml)
# ============================================================
FROM jenkins/jenkins:lts-jdk21

USER root
# ติดตั้ง Docker CLI + Compose + Buildx จาก repository ทางการของ Docker
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl \
 && install -m 0755 -d /etc/apt/keyrings \
 && curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc \
 && . /etc/os-release \
 && echo "deb [signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian ${VERSION_CODENAME} stable" \
      > /etc/apt/sources.list.d/docker.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends docker-ce-cli docker-compose-plugin docker-buildx-plugin \
 && rm -rf /var/lib/apt/lists/*
USER jenkins
