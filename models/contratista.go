// Package models describe las respuestas para Swagger. El servicio no convierte
// los datos a estas estructuras: los pasa tal como llegan de la fuente.
package models

// Proveedor es la información del contratista en Ágora
type Proveedor struct {
	IdProveedor                 string `json:"id_proveedor"`
	TipoPersona                 string `json:"tipo_persona"`
	TipoPersonaId               int    `json:"tipo_persona_id"`
	NumeroDocumento             string `json:"numero_documento"`
	NombreCompletoProveedor     string `json:"nombre_completo_proveedor"`
	IdCiudadExpedicionDocumento string `json:"id_ciudad_expedicion_documento"`
	CiudadExpedicionDocumento   string `json:"ciudad_expedicion_documento"`
	IdCiudadContacto            string `json:"id_ciudad_contacto"`
	CiudadContacto              string `json:"ciudad_contacto"`
	Direccion                   string `json:"direccion"`
	Correo                      string `json:"correo"`
	Web                         string `json:"web"`
	IdEstado                    string `json:"id_estado"`
	NombreEstado                string `json:"nombre_estado"`
	FechaRegistro               string `json:"fecha_registro"`
	FechaUltimaModificacion     string `json:"fecha_ultima_modificacion"`
}

// Representante es el representante legal de una persona jurídica
type Representante struct {
	IdProveedorJuridico         string `json:"id_proveedor_juridico"`
	PrimerNombre                string `json:"primer_nombre"`
	SegundoNombre               string `json:"segundo_nombre"`
	PrimerApellido              string `json:"primer_apellido"`
	SegundoApellido             string `json:"segundo_apellido"`
	Genero                      string `json:"genero"`
	IdTipoDocumento             string `json:"id_tipo_documento"`
	TipoDocumento               string `json:"tipo_documento"`
	NumeroDocumento             string `json:"numero_documento"`
	DigitoVerificacion          string `json:"digito_verificacion"`
	IdCiudadExpedicionDocumento string `json:"id_ciudad_expedicion_documento"`
	CiudadExpedicionDocumento   string `json:"ciudad_expedicion_documento"`
}

// IdNombre es un dato con su identificador y su nombre
type IdNombre struct {
	Id     string `json:"id"`
	Nombre string `json:"nombre"`
}

// ContratoPersona es un contrato del contratista
type ContratoPersona struct {
	Vigencia       string   `json:"vigencia"`
	NumeroContrato string   `json:"numero_contrato"`
	TipoContrato   IdNombre `json:"tipo_contrato"`
	EstadoContrato IdNombre `json:"estado_contrato"`
}

// Contratista reúne los datos del proveedor, su representante y su contrato
type Contratista struct {
	Proveedor     Proveedor         `json:"proveedor"`
	Representante Representante     `json:"representante"`
	Contratos     []ContratoPersona `json:"contratos"`
}

// RespuestaContratista es la respuesta de /v1/contratistas
type RespuestaContratista struct {
	Success bool        `json:"Success"`
	Status  int         `json:"Status"`
	Message string      `json:"Message"`
	Data    Contratista `json:"Data"`
}
