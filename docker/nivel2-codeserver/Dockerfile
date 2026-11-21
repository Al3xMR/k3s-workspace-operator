FROM debian:trixie

ENV DEBIAN_FRONTEND=noninteractive \
    TZ=America/Guayaquil \
    LANG=es_EC.UTF-8 \
    LANGUAGE=es_EC:es \
    LC_ALL=es_EC.UTF-8

RUN sed -i 's/^Components: main$/Components: main contrib non-free/' /etc/apt/sources.list.d/debian.sources && \
    apt-get update && \
    apt-get install -y --no-install-recommends \
        sudo ca-certificates curl gnupg lsb-release \
        tzdata locales man-db manpages-es \
        procps iproute2 iputils-ping openssh-client \
        git nano less unzip && \
    ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && \
    echo $TZ > /etc/timezone && \
    sed -i '/es_EC.UTF-8/s/^# //g' /etc/locale.gen && \
    locale-gen && \
    useradd -m -d /home/estudiante -s /bin/bash -G sudo estudiante && \
    echo "estudiante ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers && \
    mkdir -p /home/estudiante/workspace && \
    chown estudiante:estudiante /home/estudiante/workspace && \
    rm -rf /var/cache/apt/archives/* /var/lib/apt/lists/*

RUN curl -fsSL https://code-server.dev/install.sh | sh && \
    rm -rf /root/.cache/code-server /var/cache/apt/archives/* /var/lib/apt/lists/*

USER estudiante
WORKDIR /home/estudiante/workspace

EXPOSE 8080

CMD ["code-server", "--bind-addr", "0.0.0.0:8080", "--auth", "none", "--disable-telemetry", "/home/estudiante/workspace"]