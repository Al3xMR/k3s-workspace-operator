FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && \
    apt-get install -y --no-install-recommends sudo ca-certificates curl && \
    useradd -m -d /home/estudiante -s /bin/bash -G sudo estudiante && \
    echo "estudiante ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers && \
    rm -rf /var/cache/apt/archives/* /var/lib/apt/lists/*

RUN apt-get update && \
    apt-get install -y --no-install-recommends ttyd && \
    rm -rf /var/cache/apt/archives/* /var/lib/apt/lists/*

USER estudiante
WORKDIR /home/estudiante/workspace

EXPOSE 7681

CMD ["ttyd", "-W", "bash"]
