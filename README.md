# proveedores_mid

API MID de proveedores (ARGO) construida con Beego v2. Consulta en Ágora un contratista por su número de documento, lo completa con su contrato, su tipo de persona y su representante legal, y lo entrega con el formato de respuesta de las APIs de la OATI. No tiene base de datos y solo expone consultas.

## Especificaciones Técnicas

### Tecnologías Implementadas y Versiones

* [Golang](https://github.com/udistrital/introduccion_oas/blob/master/instalacion_de_herramientas/golang.md) 1.25
* [BeeGo](https://github.com/udistrital/introduccion_oas/blob/master/instalacion_de_herramientas/beego.md) v2.3.10 (`github.com/beego/beego/v2`) y Bee CLI v2.3.0
* [utils_oas](https://github.com/udistrital/utils_oas) v2 (`github.com/udistrital/utils_oas/v2`)
* [Docker](https://docs.docker.com/engine/install/ubuntu/)
* [Docker Compose](https://docs.docker.com/compose/)

### Variables de Entorno

```shell
PROVEEDORES_MID_HTTP_PORT=[puerto de ejecución, por defecto 8080]
PROVEEDORES_MID_RUN_MODE=[modo de ejecución: dev | prod, por defecto prod]
PARAMETER_STORE=[prefijo del Parameter Store de AWS, para X-Ray; vacío en local]
ENDP_PROVEEDORES=[recurso proveedores de Ágora, ej: http://host:puerto/wso2eiserver/services/servicio/proveedores]
ENDP_CONTRATOS_PERSONA=[recurso contratos_persona de Ágora, ej: http://host:puerto/wso2eiserver/services/servicio/contratos_persona]
ENDP_PERSONA_NATURAL_PROVEEDOR=[recurso persona_natural_proveedor de Ágora, ej: http://host:puerto/wso2eiserver/services/servicio/persona_natural_proveedor]
ENDP_PARAMETROS_CRUD=[URL de parametros_crud, ej: http://host:puerto]
TIPO_PARAMETRO_ID=[id del tipo de parámetro "Tipo Persona" en parametros_crud, ej: 132]
```

**NOTA:** Las variables se pueden ver en el fichero [conf/app.conf](conf/app.conf). Las direcciones van sin barra final. A `ENDP_PARAMETROS_CRUD` el servicio le agrega `/v1`, y si ya trae la versión no la duplica. Si falta una variable, el servicio arranca y lo avisa en el log:

* Sin `ENDP_PROVEEDORES`, la consulta responde 502.
* Sin `ENDP_PARAMETROS_CRUD` o `TIPO_PARAMETRO_ID`, el proveedor llega sin `tipo_persona_id`.
* Sin las demás, `contratos` o `representante` llegan en `null`.

### Endpoints

| Método | Ruta | Parámetros | Descripción |
|---|---|---|---|
| GET | `/v1/contratistas` | `id` (obligatorio): número de documento o NIT; letras, números y guion, hasta 20 caracteres | Contratista con su contrato, tipo de persona y representante legal |
| GET | `/` | — | Estado del servicio |

Ejemplo:

```shell
curl "http://localhost:8080/v1/contratistas?id=900000001"
```

```json
{
  "Success": true,
  "Status": 200,
  "Message": "Proveedor Encontrado",
  "Data": {
    "proveedor": { "id_proveedor": "20", "numero_documento": "900000001", "tipo_persona": "JURIDICA", "tipo_persona_id": 6712, "...": "..." },
    "representante": { "primer_nombre": "...", "numero_documento": "...", "...": "..." },
    "contratos": null
  }
}
```

| Campo de `Data` | Contenido |
|---|---|
| `proveedor` | Campos del proveedor tal como llegan de Ágora, más `tipo_persona_id`, el id del tipo de persona en parametros_crud |
| `representante` | Representante legal. Solo viene en persona jurídica; `null` si no está registrado |
| `contratos` | Lista con el primer contrato que entrega Ágora; `null` si no tiene |

El proveedor se consulta primero; los demás datos se consultan en paralelo. Si una de esas consultas falla o tarda más de 10 segundos, el dato llega en `null` (o sin `tipo_persona_id`) y el error queda en el log.

| Caso | Código | Data |
|---|---|---|
| Contratista encontrado | 200 | Objeto con los datos |
| `id` faltante o inválido | 400 | `null` |
| El contratista no existe | 404 | `null` |
| Ágora falla o responde algo inesperado | 502 | `null` (el detalle queda en el log) |
| Ágora no responde en 30 segundos | 504 | `null` |

De forma temporal también se acepta la ruta sin `/v1` ([routers/legacy.go](routers/legacy.go)).

### Ejecución del Proyecto

```shell
#1. Clonar el repositorio
git clone https://github.com/udistrital/proveedores_mid

#2. Moverse a la carpeta del repositorio
cd proveedores_mid

#3. Descargar las dependencias del proyecto
go mod download

#4. Instalar Bee CLI (si no está instalado)
go install github.com/beego/bee/v2@v2.3.0

#5. Alimentar todas las variables de entorno que utiliza el proyecto y ejecutar
PROVEEDORES_MID_HTTP_PORT=[puerto] PROVEEDORES_MID_RUN_MODE=[dev|prod] ENDP_PROVEEDORES=[recurso] ENDP_CONTRATOS_PERSONA=[recurso] ENDP_PERSONA_NATURAL_PROVEEDOR=[recurso] ENDP_PARAMETROS_CRUD=[url] TIPO_PARAMETRO_ID=[id] bee run -downdoc=true -gendoc=true
```

En modo `dev` la documentación Swagger queda disponible en `http://localhost:[puerto]/swagger/`.

### Ejecución Dockerfile

```shell
# Compilar el binario (el Dockerfile copia el ejecutable "main" y conf/app.conf)
GOOS=linux GOARCH=amd64 go build -o main

# Construir la imagen
docker build --tag=proveedores_mid . --no-cache

# Ejecutar el contenedor
docker run -p 8080:8080 --env-file .env proveedores_mid
```

### Ejecución docker-compose

```shell
#1. Crear un fichero con el nombre **.env** con las variables de entorno descritas arriba

#2. Crear la network **back_end** para los contenedores
docker network create back_end

#3. Ejecutar el compose del contenedor
docker compose up --build

#4. Comprobar que el contenedor esté en ejecución
docker ps
```

### Ejecución Pruebas

Pruebas unitarias (simulan las fuentes; no requieren red):

```shell
go test ./... -v
```

Cobertura:

```shell
go test ./... -coverpkg=./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## Licencia

This file is part of proveedores_mid.

proveedores_mid is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

proveedores_mid is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.

You should have received a copy of the GNU General Public License along with proveedores_mid. If not, see https://www.gnu.org/licenses/.
