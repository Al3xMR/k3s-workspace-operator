# Imágenes Base de Entornos de Laboratorio

Este directorio contiene las definiciones y configuraciones de las tres imágenes base utilizadas por la plataforma de laboratorios sobre K3s. Todas parten de una capa común sobre `debian:trixie` diseñada para minimizar el consumo de almacenamiento mediante deduplicación en `containerd` y garantizar un arranque rápido sin depender de Snap ni `systemd`.

---

## Estructura del directorio

```text
docker/
├── README.md
├── nivel1-ttyd/
│   └── Dockerfile
├── nivel2-codeserver/
│   └── Dockerfile
└── nivel3-kasmvnc/
    ├── Dockerfile
    ├── scripts/
    │   └── entrypoint.sh
    └── config/
        ├── firefox/
        │   └── policies.json
        ├── kasmvnc/
        │   └── kasmvnc.yaml
        └── xfce4/
            ├── helpers.rc
            ├── mimeapps.list
            └── xfconf/
                ├── xfce4-desktop.xml
                ├── xfce4-panel.xml
                ├── xfwm4.xml
                └── xsettings.xml
```

---

## Capa base compartida

Los tres `Dockerfile` comparten exactamente el mismo bloque inicial (`FROM`, `ENV` y primer `RUN`). Esto permite que Podman reutilice la caché durante la compilación y que `containerd` almacene la capa base una sola vez por nodo en K3s, compartiéndola en modo solo lectura (OverlayFS) entre todos los Pods activos.

* **Sistema base:** `debian:trixie` con repositorios `main`, `contrib` y `non-free` habilitados en `/etc/apt/sources.list.d/debian.sources`.
* **Localización:** Zona horaria `America/Guayaquil` y locale `es_EC.UTF-8` precompilado.
* **Usuario y directorio de trabajo:** Usuario `estudiante` con `sudo` sin contraseña (`NOPASSWD:ALL`) y directorio `/home/estudiante/workspace` reservado para el montaje del volumen persistente NFS (`subPath`).
* **Utilidades base:** `sudo`, `ca-certificates`, `curl`, `gnupg`, `lsb-release`, `tzdata`, `locales`, `man-db`, `manpages-es`, `procps`, `iproute2`, `iputils-ping`, `openssh-client`, `git`, `nano`, `less` y `unzip`.
* **Optimización:** Instalación con `--no-install-recommends` y limpieza de `/var/cache/apt/archives/*` y `/var/lib/apt/lists/*` en la misma capa. *(Requiere ejecutar `sudo apt update` antes de instalar paquetes en tiempo de ejecución).*

---

## Niveles de servicio

| Nivel | Imagen local | Puerto | Interfaz | Tamaño reportado* | Uso principal |
| :--- | :--- | :---: | :--- | :---: | :--- |
| **Nivel 1** | `localhost/registro-local/base-nivel1-ttyd:latest` | `7681` | Terminal web (`ttyd` 1.7.7) | ~336 MiB | Sistemas Operativos, CLI, compilación y scripting |
| **Nivel 2** | `localhost/registro-local/base-nivel2-codeserver:latest` | `8080` | IDE web (`code-server`) | ~1.0 GiB | Programación, estructuras de datos y desarrollo |
| **Nivel 3** | `localhost/registro-local/base-nivel3-kasmvnc:latest` | `6901` | Escritorio web (`KasmVNC` 1.4.0 + XFCE4) | ~1.4 GiB | Herramientas gráficas, simuladores y navegación |

*\*Los tamaños corresponden a la referencia total de cada imagen en `containerd`. Debido a la deduplicación de la capa base (~330 MiB), el espacio real combinado en disco ronda los 2.0–2.1 GiB independientemente del número de Pods en ejecución.*

### Detalles por nivel

* **Nivel 1 (`nivel1-ttyd`):** Descarga el binario estático oficial de `ttyd` (`1.7.7`) en `/usr/local/bin/ttyd` y ejecuta directamente `ttyd -W bash` sobre `/home/estudiante/workspace`.
* **Nivel 2 (`nivel2-codeserver`):** Instala `code-server`, elimina la caché del instalador (`/root/.cache/code-server`) y arranca con `--auth none`, `--disable-telemetry` y apertura directa en `/home/estudiante/workspace`.
* **Nivel 3 (`nivel3-kasmvnc`):**
  * **Escritorio y estética:** XFCE4 mínimo con una única barra inferior estilo Windows (`xfce4-whiskermenu-plugin`, lista de ventanas, bandeja del sistema, reloj y botón de mostrar escritorio). Incluye temas e iconos de Zorin OS (`ZorinBlue-Light` activo por defecto para laboratorios diurnos y `ZorinBlue-Dark` disponible como alternativa), renderizado SVG (`librsvg2-common`), fuentes (`fonts-dejavu-core`, `fonts-liberation`, `fonts-noto-color-emoji`) y fondo de `desktop-base`.
  * **Navegador endurecido:** `firefox-esr` en español (`firefox-esr-l10n-es-es`) configurado mediante `/etc/firefox/policies/policies.json` (sin telemetría, Pocket, sugerencias patrocinadas, cuentas de Firefox ni guardado de contraseñas). Declarado como navegador y visor de PDF predeterminado mediante `helpers.rc` y `mimeapps.list`.
  * **Utilidades gráficas:** `thunar`, `thunar-archive-plugin`, `gvfs`, `xdg-utils`, `xarchiver`, `mousepad`, `ristretto`, `xfce4-screenshooter`, `xfce4-taskmanager`, `xfce4-notifyd` y `xclip`. Se excluyen bloqueadores de pantalla y gestores de hardware.

---

## Compilación y pruebas locales con Podman

Ejecutar todos los comandos desde la raíz del repositorio (`~/k3s-workspace-operator`).

### Compilar las imágenes

```bash
podman build -t localhost/registro-local/base-nivel1-ttyd:latest ./docker/nivel1-ttyd/
podman build -t localhost/registro-local/base-nivel2-codeserver:latest ./docker/nivel2-codeserver/
podman build -t localhost/registro-local/base-nivel3-kasmvnc:latest ./docker/nivel3-kasmvnc/
```

### Probar en contenedores efímeros

```bash
# Nivel 1 -> http://localhost:7681
podman run --rm -d -p 7681:7681 --name test-nivel1 localhost/registro-local/base-nivel1-ttyd:latest

# Nivel 2 -> http://localhost:8080
podman run --rm -d -p 8080:8080 --name test-nivel2 localhost/registro-local/base-nivel2-codeserver:latest

# Nivel 3 -> http://localhost:6901
podman run --rm -d -p 6901:6901 --name test-nivel3 localhost/registro-local/base-nivel3-kasmvnc:latest
```

Para detener y eliminar las instancias de prueba:

```bash
podman stop test-nivel1 test-nivel2 test-nivel3
```

---

## Integración con K3s (`containerd`)

Para transferir las imágenes compiladas con Podman al almacén interno de K3s sin crear archivos `.tar` intermedios:

```bash
for img in base-nivel1-ttyd base-nivel2-codeserver base-nivel3-kasmvnc; do
  podman save "localhost/registro-local/${img}:latest" | sudo k3s ctr images import -
done
```

Verificar la disponibilidad en el clúster:

```bash
sudo k3s ctr images ls | grep registro-local
```

### Requisito en manifiestos de Kubernetes

Como las imágenes usan la etiqueta `:latest` sin un servidor de registro HTTP activo en `localhost`, todo manifiesto de Pod o plantilla generada por el Operador debe declarar explícitamente:

```yaml
image: localhost/registro-local/base-nivel1-ttyd:latest
imagePullPolicy: Never
```

---

## Creación de imágenes derivadas por curso

Las asignaturas que requieran herramientas específicas deben extender uno de los tres niveles en lugar de modificar las imágenes base:

```dockerfile
FROM localhost/registro-local/base-nivel2-codeserver:latest

USER root
RUN apt-get update && \
    apt-get install -y --no-install-recommends python3 python3-pip && \
    rm -rf /var/cache/apt/archives/* /var/lib/apt/lists/*
USER estudiante
```
