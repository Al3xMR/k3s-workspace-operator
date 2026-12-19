# Troubleshooting: K3s, NFS y Operador de Laboratorios

Registro de los problemas encontrados durante la construcción del proyecto (imágenes base, CRDs, operador en Go, almacenamiento NFS) y cómo se resolvieron. El objetivo es que cualquiera pueda **replicar el entorno desde cero** sin repetir los mismos tropiezos.

> **Cómo leer este documento**
> - Cada incidente tiene: *Síntoma → Causa → Diagnóstico → Solución → Prevención*.
> - Donde la causa **no fue confirmada**, se marca como *hipótesis*. No se presenta como hecho.
> - Al final hay un [checklist de puesta en marcha](#checklist-de-puesta-en-marcha-desde-cero) en el orden que evita casi todos estos problemas.

## Entorno de referencia

| Componente | Versión / detalle |
| :--- | :--- |
| SO del nodo | Linux Mint, *dual boot* con Windows |
| Kubernetes | K3s `v1.37.2+k3s1`, nodo único (control-plane) |
| Go | `1.27.4` (binario oficial de go.dev) |
| Librerías del operador | `controller-runtime v0.25.3`, `k8s.io/apimachinery v0.37.0` |
| Constructor de imágenes | Podman (importación a `containerd` de K3s con `k3s ctr`) |
| Almacenamiento | NFS local (`nfs-kernel-server`) en `/srv/nfs/workspaces` |
| Grupo de los CRDs | `plataforma.universidad.edu/v1alpha1` |
| Namespace de laboratorios | `lab-estudiante` |

## Índice de incidentes

| # | Área | Problema |
| :-: | :--- | :--- |
| 1 | Clúster | `x509: certificate has expired or is not yet valid` (recurrente al iniciar el equipo) |
| 2 | Clúster | Namespace atascado en `Terminating` |
| 3 | Imágenes | El Pod usa una imagen vieja aunque se importó la nueva |
| 4 | Imágenes | El servicio ya no responde en `localhost:puerto` |
| 5 | NFS | Pod en `Pending`: `persistentvolumeclaim ... not found` |
| 6 | NFS | PVC en `Pending` por `storageClassName` |
| 7 | NFS | `mount` falla al probar el NFS manualmente |
| 8 | Operador | Go no instalado / versión de `apt` demasiado antigua |
| 9 | Operador | Errores de compilación con `DeepCopy()` |
| 10 | Operador | Campos inexistentes (`Spec.Estudiante`, `Spec.Materia`) |
| 11 | Operador | `address already in use` en el puerto de métricas |
| 12 | Operador | `status.fase` se queda en `Provisioning` |
| 13 | Operador | `the object has been modified` al actualizar `status` |
| 14 | Operador | El archivo de log queda vacío |
| 15 | Operador | `namespaces "lab-estudiante" not found` al aplicar manifiestos |
| 16 | Diseño | Cambio de dominio del grupo de CRDs |

---

## 1. `x509: certificate has expired or is not yet valid` (recurrente)

**Síntoma.** `kubectl` falla contra `https://127.0.0.1:6443` con un mensaje del tipo:

```
x509: certificate has expired or is not yet valid:
current time 2026-12-10T12:18:26-05:00 is before 2026-12-10T21:09:45Z
```

Ocurrió al menos tres veces (10, 11 y 19 de diciembre), siempre tras encender o reiniciar el equipo.

**Qué significa realmente.** El certificado no está *vencido*: su `notBefore` está **en el futuro** respecto al reloj actual. En los tres casos el `notBefore` estaba unas 3 a 4 horas por delante de la hora real. Es decir, K3s generó (o rotó) sus certificados en un momento en que el reloj del sistema iba adelantado.

**Diagnóstico.**

```bash
timedatectl status
sudo openssl x509 -in /var/lib/rancher/k3s/server/tls/serving-kube-apiserver.crt -noout -dates
```

Comparar `notBefore` con `date -u`. Si `notBefore` es posterior a la hora UTC actual, es este problema. Ajustar el reloj a mano **no** lo arregla si el certificado ya quedó emitido con fecha futura.

**Solución aplicada (puntual).** Rotar certificados con K3s detenido, reiniciar y refrescar el kubeconfig:

```bash
sudo systemctl stop k3s
sudo k3s certificate rotate
sudo systemctl start k3s

mkdir -p ~/.kube
sudo cp /etc/rancher/k3s/k3s.yaml ~/.kube/config
sudo chown "$USER":"$USER" ~/.kube/config
chmod 600 ~/.kube/config

kubectl get nodes
```

Verificación: `notBefore` debe quedar anterior o igual a `date -u`, y `kubectl get nodes` debe mostrar el nodo en `Ready`.

**Qué NO funcionó (para no repetirlo).**

- Diagnosticar "el reloj va atrasado" y ajustarlo con `date -s`: el reloj ya estaba bien; el problema era el certificado.
- Mover los certificados a mano con `sudo mv /var/lib/rancher/k3s/server/tls/*.crt ...`. Falló con `cannot stat '...*.crt'`. Probable causa: el comodín `*` lo expande tu shell **antes** de `sudo`, y ese directorio solo es legible por root. Para rotar certificados usar siempre `k3s certificate rotate`.

**Prevención aplicada.** Hacer que K3s espere a que el reloj esté sincronizado antes de arrancar:

```bash
sudo systemctl enable systemd-time-wait-sync.service
sudo mkdir -p /etc/systemd/system/k3s.service.d
cat <<'EOF' | sudo tee /etc/systemd/system/k3s.service.d/time-sync.conf
[Unit]
Wants=time-sync.target
After=time-sync.target
EOF
sudo systemctl daemon-reload
systemctl show k3s.service -p After,Wants
```

Verificación: `time-sync.target` debe aparecer tanto en `Wants` como en `After`. Después de un reinicio real, `kubectl get nodes` debe responder sin errores TLS.

> **Hipótesis pendiente de confirmar (causa raíz).** Con *dual boot*, `timedatectl status` mostró `RTC in local TZ: yes` mientras `RTC time` coincidía con la hora **UTC**. Si el hardware guarda UTC pero Linux lo interpreta como hora local, al arrancar el reloj queda adelantado varias horas hasta que NTP lo corrige, y K3s puede emitir certificados en esa ventana. Para comprobarlo: tras un reinicio, antes de que NTP sincronice, comparar `date -u` con la hora UTC real. Si se confirma, la corrección de fondo es dejar Linux y Windows de acuerdo en el formato del RTC (por ejemplo, Windows en UTC y `sudo timedatectl set-local-rtc 0 --adjust-system-clock` en Linux). El *drop-in* de arriba es una mitigación, no una cura de esa causa.

---

## 2. Namespace atascado en `Terminating`

**Síntoma.** Tras `kubectl delete namespace lab-estudiante`, el namespace queda en `Terminating` y `kubectl apply` responde:

```
unable to create new content in namespace lab-estudiante because it is being terminated
```

**Causa.** Un recurso `Laboratorio` dentro del namespace quedó en `Terminating` y bloqueaba el borrado. El motivo exacto por el que quedó atascado **no se determinó**; la sospecha es un *finalizer* que nadie retiró, ocurrido mientras el operador no estaba funcionando.

**Diagnóstico.** Listar qué queda dentro del namespace:

```bash
kubectl api-resources --verbs=list --namespaced -o name \
  | xargs -n 1 kubectl get --show-kind --ignore-not-found -n lab-estudiante
```

**Solución.** Quitar los finalizers del recurso atascado:

```bash
kubectl patch laboratorio <nombre> -n lab-estudiante \
  --type=merge -p '{"metadata":{"finalizers":null}}'
```

Verificación: `kubectl get ns lab-estudiante` debe responder `NotFound`.

**Prevención.** No borrar el namespace con el operador apagado. Si se necesita limpiar, borrar primero los `Laboratorio` con el operador en ejecución.

---

## 3. El Pod usa una imagen vieja aunque se importó la nueva

**Síntoma.** Se recompilaron e importaron las imágenes (`debian:trixie`), pero el contenedor abierto seguía siendo el anterior. `kubectl get pod` mostraba `AGE 4h46m` y `kubectl apply` respondía `configured`.

**Causa.** Las imágenes usan la etiqueta `:latest` con `imagePullPolicy: Never`. Cuando un Pod ya existe con el mismo nombre de imagen, `kubectl apply` no lo reinicia ni recarga la imagen.

**Solución.** Importar las imágenes de Podman a `containerd` y **recrear el Pod**:

```bash
for img in base-nivel1-ttyd base-nivel2-codeserver base-nivel3-kasmvnc; do
  podman save "localhost/registro-local/${img}:latest" | sudo k3s ctr images import -
done
sudo k3s ctr images ls | grep registro-local

kubectl delete -f <manifiesto-del-pod>.yaml
kubectl apply  -f <manifiesto-del-pod>.yaml
```

Verificación: la columna `AGE` debe mostrar segundos, no horas. Dentro del contenedor, `lsb_release -a` debe indicar `trixie`.

**Requisito en manifiestos.** Sin un registro HTTP en `localhost`, todo Pod que use estas imágenes necesita `imagePullPolicy: Never`.

---

## 4. El servicio ya no responde en `localhost:puerto`

**Síntoma.** Antes se entraba a `localhost:8080`; con el operador ya no.

**Causa.** El servicio vive dentro de un Pod, con IP propia en la red interna de K3s (`10.42.0.x`), no en el `localhost` del host.

**Solución provisional.** Túnel temporal (sirve para probar):

```bash
kubectl port-forward -n lab-estudiante pod/<nombre-del-pod> 8080:8080
# Para varios a la vez, cambiar el puerto local: 18080:8080
```

**Nota de diseño.** Varios Pods de nivel 2 pueden usar el puerto `8080` a la vez sin chocar, porque cada Pod tiene su propia IP. El límite real es la RAM y CPU del nodo. A largo plazo, el acceso se resuelve con `Service` + `Ingress`, no con `port-forward`.

---

## 5. Pod en `Pending`: `persistentvolumeclaim "nfs-workspaces-pvc" not found`

**Síntoma.** El operador crea el Pod pero queda en `Pending`. `kubectl describe pod` muestra:

```
Warning  FailedScheduling  ... persistentvolumeclaim "nfs-workspaces-pvc" not found
```

**Causa.** El Pod monta un PVC que todavía no existía en el namespace.

**Diagnóstico.**

```bash
kubectl describe pod <nombre> -n lab-estudiante | tail -n 25
kubectl get pvc -n lab-estudiante
```

**Solución.** Crear antes el almacenamiento (ver el [checklist](#checklist-de-puesta-en-marcha-desde-cero)). Para probar sin NFS existe el modo de respaldo con `emptyDir`:

```bash
USE_EMPTYDIR_FALLBACK=true go run ./cmd/main.go
```

En ese modo **no hay persistencia**; solo sirve para validar que el contenedor arranca.

---

## 6. PVC en `Pending` por `storageClassName`

**Síntoma.** El PV está `Available` pero el PVC queda `Pending`, y `kubectl get pvc` muestra `STORAGECLASS: local-path`.

**Causa.** Si un PVC no declara `storageClassName`, Kubernetes le asigna la clase por defecto del clúster (`local-path` en K3s) y ya no enlaza con el PV estático.

**Solución.** Declarar `storageClassName: ""` **en el PV y en el PVC**:

```yaml
apiVersion: v1
kind: PersistentVolume
metadata:
  name: nfs-workspaces-pv
spec:
  capacity:
    storage: 10Gi
  accessModes: [ReadWriteMany]
  persistentVolumeReclaimPolicy: Retain
  storageClassName: ""
  nfs:
    server: 127.0.0.1
    path: /srv/nfs/workspaces
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: nfs-workspaces-pvc
  namespace: lab-estudiante
spec:
  accessModes: [ReadWriteMany]
  storageClassName: ""
  resources:
    requests:
      storage: 10Gi
  volumeName: nfs-workspaces-pv
```

Verificación: `kubectl get pv,pvc` debe mostrar ambos en `Bound`. Si hay que corregir un PVC, se borra y se recrea (`kubectl delete pvc ...` y luego `kubectl delete pv ...`).

---

## 7. `mount` falla al probar el NFS manualmente

**Síntoma.** `mkdir /mnt/test-nfs` da `Permission denied`; `mount /srv/nfs/workspaces /mnt/test-nfs` da error.

**Causa.** (a) Crear en `/mnt` requiere `sudo`. (b) Sin `-t nfs` y sin `servidor:/ruta`, `mount` interpreta el argumento como un dispositivo de bloque local.

**Solución.**

```bash
sudo mkdir -p /mnt/test-nfs
sudo mount -t nfs 127.0.0.1:/srv/nfs/workspaces /mnt/test-nfs
ls -la /mnt/test-nfs
sudo umount /mnt/test-nfs
```

**Notas de seguridad y permisos observadas.**

- `sudo exportfs -v` mostró una entrada `<world>` además de `127.0.0.1` y `10.42.0.0/16`: la ruta quedó exportada a cualquier host. Aceptable en un laboratorio aislado; **restringir antes de cualquier uso real**.
- Los directorios `subPath` los crea el kubelet como `root` con permisos `0777`. Los archivos escritos desde el Pod aparecen con el UID del usuario del contenedor (en el host se vieron como el usuario local, por coincidir el UID 1000).

---

## 8. Go no instalado / versión de `apt` demasiado antigua

**Síntoma.** `go: command not found`; `apt` ofrece `golang-go 1.21`.

**Causa.** Las versiones actuales de `controller-runtime` y `client-go` exigen un Go más reciente que el del repositorio de `apt`.

**Solución.** Instalar el binario oficial (no hay compilación):

```bash
GO_VERSION=$(curl -fsSL "https://go.dev/VERSION?m=text" | head -n1)
curl -fsSL "https://go.dev/dl/${GO_VERSION}.linux-amd64.tar.gz" -o "/tmp/${GO_VERSION}.linux-amd64.tar.gz"
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "/tmp/${GO_VERSION}.linux-amd64.tar.gz"
rm "/tmp/${GO_VERSION}.linux-amd64.tar.gz"

echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

Luego, dentro de `operator/`: `go get sigs.k8s.io/controller-runtime@latest` y `go mod tidy`. **Versionar `go.mod` y `go.sum`** garantiza las mismas dependencias en otra máquina; no versionar binarios compilados.

---

## 9. Errores de compilación con `DeepCopy()`

**Síntoma.**

```
updated.Status undefined (type *"k8s.io/apimachinery/pkg/apis/meta/v1".ObjectMeta has no field or method Status)
cannot use lab.DeepCopy() (value of type *ObjectMeta) as *Laboratorio value
```

**Causa.** Los tipos de los CRDs se escribieron a mano y no definen `DeepCopy()` sobre `Laboratorio`. Como `Laboratorio` embebe `metav1.ObjectMeta`, la llamada `lab.DeepCopy()` resolvió al método **promovido** de `ObjectMeta`, que devuelve `*ObjectMeta`.

**Solución aplicada.** Construir la copia explícitamente:

```go
updated := &plataformav1alpha1.Laboratorio{
    ObjectMeta: *lab.ObjectMeta.DeepCopy(),
    Spec:       lab.Spec,
    Status:     lab.Status,
}
```

**Recomendación (no aplicada aún).** Generar los métodos con `controller-gen` (`object` generator) o añadir `DeepCopy()` a cada tipo raíz, en lugar de mantenerlos a mano.

---

## 10. Campos inexistentes: `Spec.Estudiante`, `Spec.Materia`

**Síntoma.** `lab.Spec.Estudiante undefined`, `lab.Spec.Materia undefined`.

**Causa.** El código del controlador usaba nombres de campo que no coincidían con los tipos reales.

**Diagnóstico y solución.** Los nombres reales son `CorreoInstitucional` y `CodigoMateria`:

```bash
sed -n '/type LaboratorioSpec struct/,/^}/p' operator/api/v1alpha1/laboratorio_types.go
```

**Prevención.** Los structs de `api/v1alpha1/` deben corresponder 1:1 con los CRDs de `crds/`. Al cambiar uno, cambiar el otro y compilar.

---

## 11. `address already in use` en el puerto de métricas

**Síntoma.**

```
failed to start metrics server: failed to create listener: listen tcp :8090: bind: address already in use
```

**Causa (doble).**

1. `controller-runtime` abre métricas en `:8080` por defecto, lo que choca con `code-server` o con `kubectl port-forward ...:8080`. Se movió a `:8090` en `cmd/main.go` (`metricsserver.Options{BindAddress: ":8090"}`).
2. Una instancia anterior seguía viva: matar el `go run` padre no siempre mata el binario temporal que compiló.

**Diagnóstico y solución.**

```bash
ss -tulpn | grep 8090
ps aux | grep -E "main\.go|go-build"
pkill -f "cmd/main.go" || true
pkill -f "/tmp/go-build" || true
```

**Efecto colateral.** Con el arranque fallido, los *informers* abortan (`Timeout: failed waiting for ... Informer to sync`) y el operador no crea nada. Si ves ese error, mira primero si es este problema.

---

## 12. `status.fase` se queda en `Provisioning`

**Síntoma.** El Pod ya está `Running` pero el `Laboratorio` sigue en `Provisioning`, hasta que se fuerza un evento con `kubectl annotate ... reconcile=$(date +%s)`.

**Causa.** El controlador solo observaba `Laboratorio`. No observaba los Pods hijos, y los Pods no tenían `OwnerReference`.

**Solución.**

- Al construir el Pod: `ctrl.SetControllerReference(lab, pod, r.Scheme)`.
- En `SetupWithManager`: `.Owns(&corev1.Pod{})`.

Con esto el estado cambia solo (`Provisioning` → `Running` / `Failed`) y borrar el `Laboratorio` elimina el Pod (y el `Service`) en cascada.

---

## 13. `the object has been modified` al actualizar `status`

**Síntoma.** En los logs del operador aparece un conflicto de versión al llamar a `Status().Update(...)`. Se resolvía solo en la siguiente reconciliación.

**Causa.** Conflicto de concurrencia optimista: se actualiza con una copia en memoria cuyo `resourceVersion` ya quedó desactualizado porque hubo otra reconciliación en paralelo.

**Solución.** Releer el objeto y reintentar ante conflicto:

```go
import "k8s.io/client-go/util/retry"

err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
    var fresh plataformav1alpha1.Laboratorio
    if err := r.Get(ctx, key, &fresh); err != nil {
        return err
    }
    fresh.Status.Fase = phase
    return r.Status().Update(ctx, &fresh)
})
```

---

## 14. El archivo de log queda vacío

**Síntoma.** `go run ./cmd/main.go | tee /tmp/operator-watch.log` dejó el archivo en 0 líneas.

**Causa.** Buffering de la salida al pasar por la tubería.

**Solución.** Forzar buffer de línea y unir stderr:

```bash
go run ./cmd/main.go 2>&1 | stdbuf -oL tee /tmp/operator.log
```

Para dejarlo en segundo plano:

```bash
nohup go run ./cmd/main.go > /tmp/operator.log 2>&1 &
tail -n 15 /tmp/operator.log
```

**Confusión frecuente relacionada.** Si `kubectl apply` del `Laboratorio` no crea ningún Pod y `ESTADO` sale vacío, comprueba que el operador **esté corriendo**: se ejecuta en primer plano con `go run` y no es un servicio.

---

## 15. `namespaces "lab-estudiante" not found` al aplicar manifiestos

**Síntoma.** `kubectl apply -f ejemplo-laboratorio.yaml` falla porque el namespace no existe.

**Causa.** `kubectl` exige que el namespace exista **antes** de crear un recurso namespaced. El operador crea el namespace dentro de `Reconcile`, pero eso solo ocurre cuando ya existe un `Laboratorio`: es un círculo.

**Solución.** Crear el namespace primero o incluirlo en un manifiesto base:

```bash
kubectl create namespace lab-estudiante
```

---

## 16. Cambio de dominio del grupo de CRDs

**Contexto.** El proyecto se hizo agnóstico de institución: el grupo pasó de `plataforma.epn.edu.ec` a `plataforma.universidad.edu`, y los correos de ejemplo a `@universidad.edu`.

**Implicación.** El `group` forma parte del nombre del CRD, así que hay que eliminar los CRDs antiguos antes de registrar los nuevos. **Eliminar un CRD borra todos sus objetos.**

```bash
kubectl delete crd laboratorios.plataforma.epn.edu.ec plantillascursos.plataforma.epn.edu.ec
kubectl apply -f crds/crd-laboratorio.yaml -f crds/crd-plantilla-curso.yaml
```

Y actualizar `GroupVersion` en `operator/api/v1alpha1/groupversion_info.go` y los marcadores RBAC.

---

## Confusiones frecuentes (no son errores)

| Lo que se ve | Qué significa |
| :--- | :--- |
| `kubectl apply` responde `unchanged` | No hubo cambios, por lo tanto no se genera evento nuevo. Para ver la detección en vivo: `kubectl delete -f ...` y luego `kubectl apply -f ...`. |
| `kubectl apply` de un Pod responde `configured` | No reinicia el Pod. Hay que borrarlo y recrearlo. |
| `kubectl get ... -w` "se queda esperando" | Es lo normal: `-w` escucha cambios hasta `Ctrl+C`. |
| `Warning: v1 Endpoints is deprecated` | Aviso inofensivo; usar `EndpointSlice` (`kubectl get endpointslices`). |
| Una terminal "pensando" tras `k3s certificate rotate` | El comando ya había terminado; presionar `Enter` y verificar con `kubectl get ns`. |

---

## Checklist de puesta en marcha desde cero

Orden recomendado para evitar los incidentes anteriores.

1. **Reloj y arranque (evita #1).** NTP activo; *drop-in* `time-sync.target` aplicado a `k3s.service`; revisar el formato del RTC si hay *dual boot*.
2. **K3s y kubeconfig.** `kubectl get nodes` en `Ready`; `~/.kube/config` copiado desde `/etc/rancher/k3s/k3s.yaml`.
3. **Go (evita #8).** Binario oficial de go.dev, `go version`.
4. **Imágenes (evita #3).** Compilar con Podman, importar a `containerd`, verificar con `k3s ctr images ls`. Manifiestos con `imagePullPolicy: Never`.
5. **NFS (evita #5, #6, #7).** Instalar `nfs-kernel-server` y `nfs-common`; crear y exportar `/srv/nfs/workspaces`; probar con `mount -t nfs`.
6. **Namespace, PV y PVC (evita #5, #6, #16).** Crear `lab-estudiante`, luego PV y PVC con `storageClassName: ""`; comprobar `Bound`.
7. **CRDs.** `kubectl apply -f crds/crd-laboratorio.yaml -f crds/crd-plantilla-curso.yaml`.
8. **Operador (evita #12, #15).** Liberar el puerto `:8090`, compilar con `go build ./...` y ejecutar con `stdbuf -oL tee`.
9. **Prueba extremo a extremo.** Aplicar `PlantillaCurso` y `Laboratorio` de ejemplo.
10. **Verificación.**

```bash
kubectl get pods,svc,pvc -n lab-estudiante -o wide
kubectl get laboratorio -n lab-estudiante -o wide      # ESTADO = Running
kubectl exec -n lab-estudiante <pod> -- sh -c 'echo prueba > /home/estudiante/workspace/test.txt'
ls /srv/nfs/workspaces/<correo>/<materia>/test.txt     # persistencia en NFS
kubectl delete laboratorio <nombre> -n lab-estudiante  # el Pod y el Service desaparecen
```

---

## Pendientes abiertos

- Confirmar o descartar la hipótesis del RTC en *dual boot* (incidente #1).
- Determinar por qué un `Laboratorio` quedó en `Terminating` (incidente #2).
- Restringir la exportación NFS `<world>` (incidente #7).
- Generar los `DeepCopy` con `controller-gen` en lugar de mantenerlos a mano (incidente #10).
- Completar los marcadores `+kubebuilder:rbac` para `services` y `persistentvolumeclaims`; hoy el operador se ejecuta localmente con el kubeconfig del administrador, pero hará falta al desplegarlo dentro del clúster.

---

## Plantilla para nuevos incidentes

```markdown
## N. [Título corto]

**Síntoma.**
**Causa.** (marcar como *hipótesis* si no está confirmada)
**Diagnóstico.**
**Solución.**
**Prevención / Notas.**
```
