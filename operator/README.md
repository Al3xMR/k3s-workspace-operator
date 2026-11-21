# Operador de Kubernetes (`operator/`)

Este directorio contiene el servicio en Go encargado de automatizar el ciclo de vida de los entornos de laboratorio dentro de K3s. Utiliza la librería oficial `controller-runtime` para observar los recursos personalizados (*Custom Resources*) definidos en el grupo `plataforma.universidad.edu/v1alpha1`.

---

## Cómo funciona (y en qué se diferencia de un backend)

El operador **no es un servidor HTTP** que recibe peticiones directas de la aplicación web. Es un proceso que permanece conectado al API Server de Kubernetes mediante un mecanismo de suscripción (*watch*) y reacciona ante cambios en el estado del clúster:

1. El **backend web** (o un administrador con `kubectl`) crea, modifica o elimina un recurso `Laboratorio` en la API de Kubernetes.
2. Kubernetes valida ese recurso contra los esquemas definidos en `crds/` y notifica al **Operador**.
3. El **Operador** ejecuta su bucle de reconciliación (`Reconcile`) para asegurar que los recursos reales del clúster (Pods, Services, Ingress, volúmenes) coincidan con lo declarado en el objeto `Laboratorio`.

---

## Estructura del proyecto

```text
operator/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   └── main.go
├── api/
│   └── v1alpha1/
│       ├── groupversion_info.go
│       ├── laboratorio_types.go
│       └── plantilla_curso_types.go
└── internal/
    └── controller/
        └── laboratorio_controller.go
```

### Qué hace cada archivo

* **`go.mod` y `go.sum`:** Definen el nombre del módulo Go y fijan las versiones exactas de las dependencias (`controller-runtime`, `client-go`, `apimachinery`) para que el proyecto compile igual en cualquier máquina.
* **`api/v1alpha1/groupversion_info.go`:** Declara el grupo (`plataforma.universidad.edu`) y la versión (`v1alpha1`) de los CRDs, y registra los tipos `Laboratorio` y `PlantillaCurso` en el `Scheme` de Kubernetes para que Go sepa serializarlos y deserializarlos desde JSON/YAML.
* **`api/v1alpha1/laboratorio_types.go`:** Traduce el esquema YAML de `crd-laboratorio.yaml` a estructuras (`struct`) de Go (`LaboratorioSpec`, `LaboratorioStatus`, `Laboratorio` y `LaboratorioList`), incluyendo los métodos `DeepCopy` exigidos por la interfaz `runtime.Object` de Kubernetes.
* **`api/v1alpha1/plantilla_curso_types.go`:** Equivalente en Go de `crd-plantilla-curso.yaml` (`PlantillaCursoSpec`, `PlantillaCursoStatus`, `PlantillaCurso` y `PlantillaCursoList`).
* **`internal/controller/laboratorio_controller.go`:** Contiene la lógica del controlador:
  * `SetupWithManager`: indica al operador que debe vigilar todos los objetos de tipo `Laboratorio`.
  * `Reconcile`: función que se dispara automáticamente cada vez que un `Laboratorio` se crea, actualiza o elimina. Consulta el objeto actual en la API de K3s y ejecuta las acciones necesarias.
* **`cmd/main.go`:** Punto de entrada del programa. Carga el esquema de Kubernetes y los CRDs propios, lee la configuración local del clúster (`KUBECONFIG` o `~/.kube/config`), inicializa el `Manager`, registra los controladores y mantiene el proceso escuchando eventos hasta recibir una señal de apagado (`Ctrl+C` / `SIGTERM`).

---

## Requisitos previos

* **Go** instalado (versión reciente desde `go.dev`; probado con `go1.27.4`).
* **K3s** en ejecución y archivo `kubeconfig` accesible para tu usuario (`kubectl get nodes` debe responder sin errores).
* **CRDs registrados** en el clúster bajo el dominio `plataforma.universidad.edu`:

```bash
kubectl apply -f ../crds/crd-laboratorio.yaml -f ../crds/crd-plantilla-curso.yaml
kubectl get crd | grep plataforma.universidad.edu
```

---

## Ejecución y pruebas locales

Todos los comandos se ejecutan desde el directorio `operator/`.

### 1. Descargar dependencias (primera vez o al cambiar `go.mod`)

```bash
go mod tidy
```

### 2. Iniciar el operador en modo desarrollo

```bash
go run ./cmd/main.go
```

Al arrancar correctamente, el operador se conecta a la API local de K3s, levanta su servidor de métricas en el puerto `:8090` (movido desde `:8080` para no chocar con `code-server` durante pruebas locales con `port-forward`) e inicia los *workers* del controlador `laboratorio`.

### 3. Probar eventos en vivo

Con el operador corriendo en una terminal, abre una segunda terminal y aplica o elimina un recurso de ejemplo:

```bash
# Crear un laboratorio -> el operador registra "Laboratorio detectado" con sus campos
kubectl apply -f ../crds/ejemplo-laboratorio.yaml

# Eliminar el laboratorio -> el operador registra "Laboratorio eliminado"
kubectl delete -f ../crds/ejemplo-laboratorio.yaml
```

Para detener el operador, presiona `Ctrl+C` en la primera terminal.

