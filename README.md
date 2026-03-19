# 🏗️ Guía Definitiva: Cómo crear un nuevo Microservicio IaaS ("Golden Standard")

Este repositorio (`go-iaas-service-template`) contiene la arquitectura base estricta y limpia que todos los microservicios de la plataforma Eric deben seguir.

A continuación, encontrarás el paso a paso exacto para **clonar este repositorio y crear un nuevo microservicio** funcional, aplicando las reglas de infraestructura, base de datos y Protobuf.

---

## 🚀 Paso 1: Clonar y Preparar el Repositorio

1. **Copiar el Template:**
   Haz una copia local completa de esta carpeta y renómbrala al nombre de tu nuevo servicio (por ejemplo, `go-iaas-service-midominio`).

2. **Reemplazar el Nombre del Módulo:**
   Abre el archivo `go.mod` y cambia la primera línea:
   ```go
   module github.com/dynamicops-ltd/go-iaas-service-midominio
   ```
   *Nota: Debes hacer un Buscar/Reemplazar global en todo el proyecto cambiando `go-iaas-service-template` por `go-iaas-service-midominio` (para no romper los imports en el código).*

3. **Renombrar directorios y archivos core:**
   - Renombra la carpeta `proto/template` a `proto/midominio`.
   - Renombra `cmd/template` a `cmd/midominio`.

---

## 📜 Paso 2: Definir el Contrato (Protobuf)

El diseño comienza siempre por el archivo `.proto`. Ve al directorio `proto/` (ahora `proto/midominio/v1/midominio.proto`) y define tus mensajes respetando estas **Reglas de Oro Inquebrantables**:

1. **IDs de Sistema:** Toda llave principal (`id`, `user_id`) debe ser **`string`** (por debajo serán UUIDs).
2. **Aislamiento de Proyecto (ProjectID):** Es el **ÚNICO** ID en todo el sistema que debe ser **`int64`**. NINGÚN servicio puede obviar este campo.
3. **Fechas:** Todo `created_at`, `updated_at` o fecha de negocio debe viajar a través de gRPC como **`string`** (Formato RFC3339 UTC).
4. **Relaciones (Regla de Oro #4):** Los arreglos de relaciones (IDs de otras entidades) **SIEMPRE** se definen como **`repeated string related_ids`**.
   *   **⚠️ ADVERTENCIA:** El cliente (Bruno/Frontend) **DEBE** enviar una lista de textos puros `["id-1", "id-2"]`. Si envía objetos `[{"id": "id-1"}]`, el sistema fallará o guardará basura (`[object Object]`).

**Ejemplo de Proto Perfecto:**
```protobuf
message Entidad {
  string id = 1;
  int64 project_id = 2; // OBLIGATORIO INT64
  string name = 3;
  repeated string tag_ids = 4; // Lista de textos, NO objetos
  string created_at = 5; // OBLIGATORIO STRING
  string updated_at = 6;
}
```

---

## ⚙️ Paso 3: Compilar los Contratos (Makefile)

Cada vez que alteres un `.proto`, debes recompilar los *stubs* de Go para que el código backend actualice sus firmas de métodos.

Ejecuta en consola en la raíz de tu proyecto:
```bash
make proto
```
*(El `Makefile` ya está diseñado para ejecutar `buf generate` y acto seguido un `go mod tidy` para limpiar ramas muertas).*

---

## 🐘 Paso 4: Base de Datos (Conexión Estricta .env y config)

Tus microservicios necesitan una conexión blindada a PostgreSQL usando DSN en formato URL.

1. **Crea el archivo `.env` local:**
   ```env
   GRPC_PORT=50051  # O el puerto único que la red te haya asignado
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=localpass  # CRÍTICO: Nunca dejes esto vacío o sin signo igual
   DB_NAME=iaas_db
   DB_SSLMODE=disable
   ```

2. **Módulo `internal/config/config.go`:**
   Este archivo del template ya parsea correctamente enteros. No debes modificarlo más allá de asegurarte de que lee las variables de ese `.env`.

3. **Iniciador `internal/server/database.go`:**
   Asegúrate de que la conexión `dsn` usa el formato estricto *Postgres URL*:
   ```go
   dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSL)
   ```

---

## 🛠️ Paso 5: Estandarizar el Modelo Relacional (GORM)

Ve a `internal/models/midominio.go`. Este es tu modelo físico de base de datos.
Tus campos **DEBEN** heredar estas etiquetas GORM estrictas:
(*Nota: La carpeta SIEMPRE es plural `models`*).

```go
type Entidad struct {
	ID        uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID int64     `gorm:"index;not null"`
	Name      string    `gorm:"type:text;not null"`

	// Relaciones N a M se "aplastan" en texto separado por comas:
	TagIDs    string    `gorm:"type:text"` 
	
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// OBLIGATORIO: Generador de UUID para la creación de registros
func (m *Entidad) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == uuid.Nil { // o m.ID == "" si fuese string
		m.ID = uuid.New()
	}
	return nil
}
```

// IMPORTANTE: La función AutoMigrate NO debe estar aquí. 
// Se define inline en `internal/db/db.go` para mantener los modelos limpios.

---

Aquí construyes el servidor gRPC que mapea entre los Proto Request y tu DB GORM.

**Regla de Oro de Observabilidad:**
- **PROHIBIDO** inyectar campos `logger` en el struct del servicio. 
- La plataforma usa un sistema centralizado en el paquete `obs` (vía interceptores gRPC).
- El struct solo debe tener `repo` y `publisher`.

```go
type MyService struct {
	pb.UnimplementedMyServiceServer
	repo      repo.MyRepository
	publisher eventregistry.EventPublisher
}
```

**Regla vital de Mapeo (Capa de Servicio):**
Las bases de datos se manejan en `time.Time` y las relaciones en `string` plano. Protobuf usa `string` y `repeated string`.

```go
func modelToProto(m *model.Entidad) *pb.Entidad {
	p := &pb.Entidad{
		Id:        m.ID.String(),
		ProjectId: m.ProjectID,
		Name:      m.Name,
		CreatedAt: m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: m.UpdatedAt.UTC().Format(time.RFC3339),
	}
    
    // Mapeo de Relaciones (Regla 4):
    if len(m.TagIDs) > 0 {
        p.TagIds = strings.Split(m.TagIDs, ",")
    }
    
    return p
}

func protoToModel(p *pb.Entidad) *model.Entidad {
    m := &model.Entidad{
        ProjectID: p.ProjectId,
        Name:      p.Name,
        // ...
    }
    
    // Mapeo inverso de Relaciones:
    m.TagIDs = strings.Join(p.GetTagIds(), ",")
    
    return m
}
```

---

---

## 📡 Paso 7: Registro de Eventos (EventRegistry)

Para mantener la consistencia en la comunicación asíncrona (NATS), cada servicio debe tener 4 archivos en `internal/eventregistry/`:

1.  **`events.go`**: Define los `structs` de los payloads (ej: `MyEventPayload`).
2.  **`subjects.go`**: Define las constantes de los sujetos con prefijo de versión: `midominio.v1.created`.
3.  **`publisher.go`**: Lógica estandarizada de publicación.
4.  **`subscriber.go`**: Lógica estandarizada de suscripción/escucha.

---

## ✅ Paso 8: Validar la Compilación

Terminados los pasos anteriores, tu microservicio gRPC será perfecto. 

Prueba su integridad con:
```bash
go build ./...
```
Si el resultado no muestra ningún texto de error rojo, **has completado el Golden Standard**. Ahora puedes enviar tus firmas de Git y empujar tu PR.
