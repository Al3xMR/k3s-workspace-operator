FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && \
    apt-get install -y --no-install-recommends sudo ca-certificates curl && \
    useradd -m -d /home/estudiante -s /bin/bash -G sudo estudiante && \
    echo "estudiante ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers && \
    rm -rf /var/cache/apt/archives/* /var/lib/apt/lists/*

RUN curl -fsSL https://code-server.dev/install.sh | sh && \
    rm -rf /root/.cache/code-server /var/cache/apt/archives/* /var/lib/apt/lists/*

USER estudiante
WORKDIR /home/estudiante/workspace

EXPOSE 8080

CMD ["code-server", "--bind-addr", "0.0.0.0:8080", "--auth", "none", "--disable-telemetry"]
