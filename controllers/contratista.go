package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/beego/beego/v2/core/logs"

	"github.com/udistrital/proveedores_mid/services"
)

// formatoID admite documentos y NIT. 20 es el largo de
// contrato_general.proveedor_numero_documento en gestion_contractual_crud.
var formatoID = regexp.MustCompile(`^[A-Za-z0-9-]{1,20}$`)

// ContratistaController consulta los contratistas (proveedores) registrados en Ágora
type ContratistaController struct {
	BaseController
}

// URLMapping ...
func (c *ContratistaController) URLMapping() {
	c.Mapping("GetAll", c.GetAll)
}

// GetAll ...
// @Title Get All
// @Description Consulta un contratista por su número de documento. Data trae el proveedor, el primer contrato que entrega la fuente y, en persona jurídica, el representante legal
// @Param	id	query	string	true	"Número de documento o NIT: letras, números y guion, hasta 20 caracteres. Ej: 1234567890"
// @Success 200 {object} models.RespuestaContratista
// @Failure 400 id faltante o inválido
// @Failure 404 el contratista no existe
// @Failure 502 Ágora falló o respondió algo inesperado
// @Failure 504 Ágora no respondió a tiempo
// @router / [get]
func (c *ContratistaController) GetAll() {
	id := c.GetString("id")
	c.enmascararID()
	if id == "" {
		c.responder(http.StatusBadRequest, "El id es requerido", nil)
		return
	}
	if !formatoID.MatchString(id) {
		c.responder(http.StatusBadRequest, "El id solo admite letras, números y guion, hasta 20 caracteres", nil)
		return
	}

	contratista, err := services.ConsultarContratista(c.Ctx.Request.Context(), id)
	var data json.RawMessage
	if err == nil {
		data, err = json.Marshal(contratista)
	}
	switch {
	case err == nil:
		c.responder(http.StatusOK, "Proveedor Encontrado", data)
	case errors.Is(err, services.ErrNoEncontrado):
		c.responder(http.StatusNotFound, "Proveedor no encontrado", nil)
	case errors.Is(err, services.ErrTiempoAgotado):
		logs.Error("error consultando el contratista: %v", err)
		c.responder(http.StatusGatewayTimeout, "El servicio de proveedores no respondió a tiempo", nil)
	default:
		// El detalle queda solo en el log.
		logs.Error("error consultando el contratista: %v", err)
		c.responder(http.StatusBadGateway, "No fue posible consultar el servicio de proveedores", nil)
	}
}
