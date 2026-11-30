# Sistema de Gestión de Objetos Perdidos

API RESTful desarrollada en Go y MariaDB para centralizar el reporte, validación de propiedad y devolución de objetos extraviados dentro de una institución educativa.

## Arquitectura y Filosofía de Diseño

El sistema modela el ciclo de vida de un objeto perdido mediante cinco ejes operativos:

1. **Quién:** Identificación inequívoca de estudiantes y moderadores mediante registro de usuarios (evitando texto libre y suplantación).
2. **Cuándo:** Registro de fecha, hora y bloque horario/clase tanto del hallazgo como del extravío.
3. **Dónde:** Ubicación física del hallazgo y del siniestro.
4. **Cómo (Verificación de propiedad):** Separación estricta entre `descripcion_publica` (visible en el muro general) y `detalle_oculto` (atributo privado conocido únicamente por quien encontró el objeto y su dueño real).
5. **Por qué:** Trazabilidad completa del estado del objeto (`disponible` -> `en_verificacion` -> `devuelto`) y canal de comunicación controlado sin exponer datos personales de forma abierta.

## Stack Tecnológico

* **Lenguaje:** Go 1.22+ (enrutamiento nativo `net/http` con parámetros de ruta y métodos HTTP).
* **Base de Datos:** MariaDB / MySQL (administrado vía phpMyAdmin).
* **Driver SQL:** `github.com/go-sql-driver/mysql`.
* **Testing:** Paquete estándar `testing` y `net/http/httptest`.

## Modelo de Datos (MariaDB)

El esquema relacional consta de 4 tablas:

* **`usuarios`**: Almacena `id`, `nombre_completo`, `anio_division`, `email` y `rol` (`estudiante` | `moderador`).
* **`objetos_encontrados`**: Registra los hallazgos. Omite `detalle_oculto` en las consultas públicas del muro para preservar el criterio de validación.
* **`reclamos`**: Vincula a un usuario reclamante con un objeto (`objeto_id` acepta `NULL` para reclamos preventivos de objetos aún no publicados). Estados: `pendiente`, `aprobado`, `rechazado`.
* **`mensajes_chat`**: Persiste la conversación entre el reportante y el reclamante. Solo admite lectura y escritura cuando el reclamo asociado tiene estado `aprobado`.

## Seguridad y Control de Abuso

* **Rate Limiting (Anti-Spam):** Middleware en memoria con exclusión mutua (`sync.Mutex`) que limita a 5 publicaciones por minuto por dirección IP en `POST /api/objetos`, respondiendo `429 Too Many Requests` ante intentos de saturación.
* **Control de Acceso en Chat (Prevención de IDOR):** Los endpoints de mensajería validan que el reclamo esté `aprobado` y que el `X-User-ID` pertenezca exclusivamente al creador del reclamo o al usuario que reportó el hallazgo.
* **Consultas Parametrizadas:** Uso estricto de placeholders (`?`) en `database/sql` para prevenir inyección SQL.

## Estructura del Proyecto

```text
.
├── schema.sql      # Definición de tablas, claves foráneas y datos semilla
├── go.mod          # Declaración del módulo y dependencias
├── go.sum          # Checksums de dependencias (generado con go mod tidy)
├── models.go       # Structs de dominio y etiquetas de serialización JSON
├── db.go           # Configuración del pool de conexiones a MariaDB
├── handlers.go     # Lógica de negocio, middlewares y controladores HTTP
├── main.go         # Punto de entrada y registro de rutas
└── main_test.go    # Pruebas unitarias de integración HTTP
```

## Instalación y Ejecución

### 1. Configurar Base de Datos
Importar el archivo `schema.sql` desde phpMyAdmin o mediante terminal:

```bash
mysql -u root -p < schema.sql
```

### 2. Instalar Dependencias
```bash
go mod tidy
```

### 3. Variables de Entorno
El servidor utiliza por defecto la cadena de conexión local sin contraseña (`root:@tcp(127.0.0.1:3306)/objetos_perdidos?parseTime=true`). Para personalizarla:

```bash
export DB_DSN="usuario:password@tcp(127.0.0.1:3306)/objetos_perdidos?parseTime=true"
```

### 4. Iniciar el Servidor
```bash
go run .
```
El servicio queda escuchando en `http://localhost:8080`.

### 5. Ejecutar Pruebas
```bash
go test -v -race ./...
```

## Referencia de Endpoints

| Método | Ruta | Headers | Descripción |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/objetos` | - | Lista objetos no devueltos sin exponer `detalle_oculto`. |
| `POST` | `/api/objetos` | `Content-Type: application/json` | Publica un nuevo objeto encontrado (sujeto a Rate Limit). |
| `POST` | `/api/reclamos` | `Content-Type: application/json` | Registra un reclamo con pruebas de propiedad. |
| `PUT` | `/api/reclamos/{id}/verificar` | `Content-Type: application/json` | Aprueba (`{"aprobado": true}`) o rechaza un reclamo. |
| `GET` | `/api/reclamos/{id}/chat` | `X-User-ID: <id>` | Obtiene el historial de mensajes si el reclamo está aprobado. |
| `POST` | `/api/reclamos/{id}/chat` | `X-User-ID: <id>` | Envía un mensaje en un reclamo aprobado. |
| `PUT` | `/api/objetos/{id}/entregar` | `Content-Type: application/json` | Marca el objeto como `devuelto` y registra el receptor. |

## Ejemplos de Uso (cURL)

### Publicar objeto encontrado
```bash
curl -X POST http://localhost:8080/api/objetos \
  -H "Content-Type: application/json" \
  -d '{
    "usuario_reporta_id": 1,
    "titulo": "Calculadora Científica",
    "descripcion_publica": "Casio negra encontrada en laboratorio",
    "detalle_oculto": "Tiene una etiqueta con iniciales M.G. en la tapa",
    "lugar_hallazgo": "Laboratorio 2",
    "bloque_clase": "3ra hora",
    "fecha_hallazgo": "2026-11-30 10:00:00"
  }'
```

### Crear reclamo de propiedad
```bash
curl -X POST http://localhost:8080/api/reclamos \
  -H "Content-Type: application/json" \
  -d '{
    "objeto_id": 1,
    "usuario_reclama_id": 2,
    "descripcion_prueba": "Es una Casio fx-82MS con mis iniciales M.G. pegadas atrás",
    "lugar_perdida": "Laboratorio 2",
    "fecha_perdida": "2026-11-30 09:40:00"
  }'
```

### Aprobar reclamo y habilitar chat
```bash
curl -X PUT http://localhost:8080/api/reclamos/1/verificar \
  -H "Content-Type: application/json" \
  -d '{"aprobado": true}'
```

### Enviar mensaje en el chat
```bash
curl -X POST http://localhost:8080/api/reclamos/1/chat \
  -H "Content-Type: application/json" \
  -H "X-User-ID: 2" \
  -d '{"contenido": "Nos encontramos en preceptoría en el próximo recreo"}'
```

### Confirmar entrega y cerrar caso
```bash
curl -X PUT http://localhost:8080/api/objetos/1/entregar \
  -H "Content-Type: application/json" \
  -d '{"entregado_a_id": 2}'
```

## Flujo de Trabajo Completo

1. **Publicar:** Un estudiante encuentra un objeto y lo publica con `descripcion_publica` (para el muro) y `detalle_oculto` (secreto de validación).
2. **Buscar:** Otro estudiante busca en el muro de objetos disponibles.
3. **Reclamar:** Si encuentra su objeto, crea un reclamo describiendo pruebas de propiedad (incluyendo el `detalle_oculto` que solo el dueño conoce).
4. **Verificar:** Un moderador aprueba o rechaza el reclamo comparando la prueba con el `detalle_oculto`.
5. **Chatear:** Si se aprueba, se habilita el chat entre quien encontró y quien reclamó para coordinar la entrega.
6. **Entregar:** Al entregar físicamente, el objeto se marca como `devuelto` y deja de aparecer en el muro.

## Notas para la Defensa Oral

* Go es compilado a binario nativo, sin JVM, tipado estático y con recolector de basura.
* No hay herencia de clases; se usa composición e interfaces implícitas.
* Los errores se manejan como valores de retorno (`if err != nil`), no con excepciones.
* La visibilidad se define por mayúscula (exportado/público) o minúscula (privado al paquete).
* La concurrencia se basa en goroutines y channels; `net/http` lanza una goroutine por cada request.
* Cada request se maneja de forma aislada, por eso el rate limiting usa `sync.Mutex` para proteger el mapa compartido.
