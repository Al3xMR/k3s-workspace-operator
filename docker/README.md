# Imágenes Base de Contenedores (`/docker`)

Este directorio contiene las definiciones (`Dockerfiles`) y archivos de configuración de los entornos base utilizados para instanciar los laboratorios de los estudiantes en K3s.

La arquitectura divide los entornos en tres **Niveles de Servicio**, asignando la imagen correspondiente según los requerimientos de cada asignatura.

## Estructura de Directorios

```text
docker/
├── nivel1-ttyd/
│   └── Dockerfile          # Entorno CLI ligero (Terminal web)
├── nivel2-codeserver/
│   └── Dockerfile          # Entorno de desarrollo IDE (VS Code web)
└── nivel3-kasmvnc/
    ├── Dockerfile          # Entorno de escritorio gráfico (XFCE4 + KasmVNC)
    ├── entrypoint.sh       # Script de inicialización del servidor VNC
    └── kasmvnc.yaml        # Configuración de red y resolución de KasmVNC

```

## Niveles de Servicio Implementados

* **Nivel 1 (`ttyd`):** Entorno de terminal pura accesible desde el navegador. Orientado a fundamentos de programación, bases de datos por CLI y redes. Expone el puerto `7681`.
* **Nivel 2 (`code-server`):** Entorno visual basado en VS Code Web con telemetría deshabilitada. Orientado a desarrollo web, programación orientada a objetos y arquitectura de software. Expone el puerto `8080`.
* **Nivel 3 (`kasmvnc`):** Entorno de escritorio gráfico completo sobre XFCE4 mínimo, transmitido vía WebSocket/HTTP sin requerir cliente VNC local. Orientado a asignaturas que exigen herramientas GUI (IDEs de escritorio, simuladores, diseño o graficación). Expone el puerto `6901`.

## Decisiones de Diseño, Seguridad y Optimización

1. **Aislamiento Rootless:** Todos los contenedores inician bajo el usuario sin privilegios `estudiante` (UID > 1000) sobre Ubuntu 24.04.
2. **Privilegios Internos (`sudo`):** El usuario `estudiante` pertenece al grupo `sudo` con `NOPASSWD`, permitiendo instalar paquetes o compilar dependencias dentro de su entorno efímero.
3. **Deduplicación de Capas:** Los tres `Dockerfiles` comparten una primera capa idéntica (`sudo`, `ca-certificates`, `curl` y creación del usuario `estudiante`). Esto permite que `containerd` almacene y cargue esa capa una sola vez para todos los Pods del clúster.
4. **Reducción de Peso:** Se emplea `--no-install-recommends` y la limpieza en la misma capa `RUN` de paquetes `.deb` descargados (`/var/cache/apt/archives/*`), el caché del instalador de `code-server` y documentación innecesaria en el entorno gráfico.
5. **Punto de Montaje Persistente:** Los tres niveles fijan `/home/estudiante/workspace` como `WORKDIR`. El sistema operativo del contenedor es volátil; únicamente este directorio se enlaza al volumen NFS compartido mediante `subPath`.

## Guía de Compilación Local (Podman)

Ejecuta los siguientes comandos desde la raíz del repositorio (`~/k3s-workspace-operator`).

### 1. Construir las imágenes

```bash
podman build -t localhost/registro-local/base-nivel1-ttyd:latest ./docker/nivel1-ttyd/
podman build -t localhost/registro-local/base-nivel2-codeserver:latest ./docker/nivel2-codeserver/
podman build -t localhost/registro-local/base-nivel3-kasmvnc:latest ./docker/nivel3-kasmvnc/
```

Verificar el peso resultante:

```bash
podman images | grep registro-local
```

### 2. Probar localmente (Opcional)

```bash
podman run --rm -d -p 7681:7681 --name test-ttyd localhost/registro-local/base-nivel1-ttyd:latest
podman run --rm -d -p 8080:8080 --name test-codeserver localhost/registro-local/base-nivel2-codeserver:latest
podman run --rm -d -p 6901:6901 --name test-kasmvnc localhost/registro-local/base-nivel3-kasmvnc:latest
```

* Nivel 1: `http://localhost:7681`
* Nivel 2: `http://localhost:8080`
* Nivel 3: `http://localhost:6901`

### 3. Importar al runtime de K3s (`containerd`)

Para usar las imágenes en el clúster local sin un registro remoto:

```bash
podman save localhost/registro-local/base-nivel1-ttyd:latest | sudo k3s ctr images import -
podman save localhost/registro-local/base-nivel2-codeserver:latest | sudo k3s ctr images import -
podman save localhost/registro-local/base-nivel3-kasmvnc:latest | sudo k3s ctr images import -
```

Confirmar que K3s registró las imágenes:

```bash
sudo k3s ctr images ls | grep registro-local
```

### 4. Prueba de Ejecución en K3s

Crea un manifiesto temporal (`test-pod.yaml`) usando `imagePullPolicy: Never` para forzar la imagen local (ejemplo con Nivel 3; para Nivel 1 o 2 cambia la imagen y el puerto a `7681` u `8080`):

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: test-kasmvnc
  namespace: lab-estudiante
spec:
  containers:
  - name: workspace
    image: localhost/registro-local/base-nivel3-kasmvnc:latest
    imagePullPolicy: Never
    ports:
    - containerPort: 6901
```

Despliegue y verificación:

```bash
kubectl apply -f test-pod.yaml
kubectl get pods -n lab-estudiante
kubectl port-forward pod/test-kasmvnc 6901:6901 -n lab-estudiante
```

Abre `http://localhost:6901` en el navegador para validar el escritorio XFCE4. Al finalizar, detén el reenvío con `Ctrl+C` y elimina el Pod:

```bash
kubectl delete -f test-pod.yaml
```
