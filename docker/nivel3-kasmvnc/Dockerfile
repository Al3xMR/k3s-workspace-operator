FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && \
    apt-get install -y --no-install-recommends sudo ca-certificates curl && \
    useradd -m -d /home/estudiante -s /bin/bash -G sudo estudiante && \
    echo "estudiante ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers && \
    rm -rf /var/cache/apt/archives/* /var/lib/apt/lists/*

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        dbus-x11 \
        xfce4-session \
        xfce4-panel \
        xfce4-terminal \
        xfwm4 \
        xfdesktop4 \
        thunar \
        fonts-dejavu-core && \
    curl -fsSL https://github.com/kasmtech/KasmVNC/releases/download/v1.4.0/kasmvncserver_noble_1.4.0_amd64.deb -o /tmp/kasmvnc.deb && \
    apt-get install -y --no-install-recommends /tmp/kasmvnc.deb && \
    usermod -aG ssl-cert estudiante && \
    rm -rf /tmp/kasmvnc.deb /var/cache/apt/archives/* /var/lib/apt/lists/* /usr/share/doc/* /usr/share/man/*

COPY kasmvnc.yaml /etc/kasmvnc/kasmvnc.yaml
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

USER estudiante
WORKDIR /home/estudiante/workspace

RUN mkdir -p /home/estudiante/.vnc && \
    printf "estudiante\nestudiante\n" | kasmvncpasswd -u estudiante -wo && \
    touch /home/estudiante/.vnc/.de-was-selected && \
    printf '#!/bin/sh\nunset SESSION_MANAGER\nunset DBUS_SESSION_BUS_ADDRESS\nexec startxfce4\n' > /home/estudiante/.vnc/xstartup && \
    chmod +x /home/estudiante/.vnc/xstartup

EXPOSE 6901

CMD ["/usr/local/bin/entrypoint.sh"]
