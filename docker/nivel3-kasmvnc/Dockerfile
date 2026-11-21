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

ARG KASMVNC_VERSION=1.4.0

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        dbus-x11 \
        xfce4-session \
        xfce4-panel \
        xfce4-whiskermenu-plugin \
        xfce4-terminal \
        xfce4-settings \
        xfce4-notifyd \
        xfce4-screenshooter \
        xfce4-taskmanager \
        xfwm4 \
        xfdesktop4 \
        thunar \
        thunar-archive-plugin \
        gvfs \
        xdg-utils \
        xarchiver \
        mousepad \
        ristretto \
        xclip \
        librsvg2-common \
        adwaita-icon-theme \
        gtk2-engines-murrine \
        desktop-base \
        fonts-dejavu-core \
        fonts-liberation \
        fonts-noto-color-emoji \
        firefox-esr \
        firefox-esr-l10n-es-es && \
    git clone --depth 1 https://github.com/ZorinOS/zorin-desktop-themes.git /tmp/zorin-themes && \
    git clone --depth 1 https://github.com/ZorinOS/zorin-icon-themes.git /tmp/zorin-icons && \
    mkdir -p /usr/share/themes /usr/share/icons && \
    cp -r /tmp/zorin-themes/ZorinBlue-Light /tmp/zorin-themes/ZorinBlue-Dark /usr/share/themes/ && \
    cp -r /tmp/zorin-icons/Zorin /tmp/zorin-icons/ZorinBlue-Light /tmp/zorin-icons/ZorinBlue-Dark /usr/share/icons/ && \
    curl -fsSL "https://github.com/kasmtech/KasmVNC/releases/download/v${KASMVNC_VERSION}/kasmvncserver_trixie_${KASMVNC_VERSION}_amd64.deb" -o /tmp/kasmvnc.deb && \
    apt-get install -y --no-install-recommends /tmp/kasmvnc.deb && \
    usermod -aG ssl-cert estudiante && \
    rm -rf /tmp/zorin-themes /tmp/zorin-icons /tmp/kasmvnc.deb /var/cache/apt/archives/* /var/lib/apt/lists/*

COPY config/kasmvnc/kasmvnc.yaml /etc/kasmvnc/kasmvnc.yaml
COPY config/firefox/policies.json /etc/firefox/policies/policies.json
COPY scripts/entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

USER estudiante
WORKDIR /home/estudiante/workspace

RUN mkdir -p /home/estudiante/.config/xfce4/xfconf/xfce-perchannel-xml
COPY --chown=estudiante:estudiante config/xfce4/xfconf/ /home/estudiante/.config/xfce4/xfconf/xfce-perchannel-xml/
COPY --chown=estudiante:estudiante config/xfce4/helpers.rc /home/estudiante/.config/xfce4/helpers.rc
COPY --chown=estudiante:estudiante config/xfce4/mimeapps.list /home/estudiante/.config/mimeapps.list

RUN mkdir -p /home/estudiante/.vnc && \
    printf "estudiante\nestudiante\n" | kasmvncpasswd -u estudiante -wo && \
    touch /home/estudiante/.vnc/.de-was-selected && \
    printf '#!/bin/sh\nunset SESSION_MANAGER\nunset DBUS_SESSION_BUS_ADDRESS\nexec startxfce4\n' > /home/estudiante/.vnc/xstartup && \
    chmod +x /home/estudiante/.vnc/xstartup

EXPOSE 6901

CMD ["/usr/local/bin/entrypoint.sh"]