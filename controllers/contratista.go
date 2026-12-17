package controllers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/core/validation"

	"github.com/udistrital/proveedores_mid/services"
)

// parametrosContratista son los parámetros de GetAll. label es el nombre en la
// URL. El id es un documento o un NIT.
type parametrosContratista struct {
	ID string `label:"id" valid:"Required;MaxSize(20);Match(/^[A-Za-z0-9-]+$/)"`
}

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
	p := parametrosContratista{ID: c.GetString("id")}
	c.enmascararID()
	if !c.validar(p) {
		return
	}
	contratista, err := services.ConsultarContratista(c.Ctx.Request.Context(), p.ID)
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

// validar revisa el id con las reglas de su etiqueta valid. Si no cumple,
// responde 400 y devuelve false.
func (c *ContratistaController) validar(parametros parametrosContratista) bool {
	v := validation.Validation{}
	if ok, err := v.Valid(parametros); err != nil {
		logs.Error("error al validar los parámetros: %v", err)
		c.responder(http.StatusInternalServerError, "No fue posible validar los parámetros", nil)
		return false
	} else if ok {
		return true
	}
	// Los mensajes nombran el id: la regla Match no usa la etiqueta label.
	mensaje := "El id solo admite letras, números y guion, hasta 20 caracteres"
	if v.Errors[0].Value == "" {
		mensaje = "El id es requerido"
	}
	c.responder(http.StatusBadRequest, mensaje, nil)
	return false
}
