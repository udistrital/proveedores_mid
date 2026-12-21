package controllers

import (
	"net/http"

	"github.com/udistrital/utils_oas/v2/auditoria"
	"github.com/udistrital/utils_oas/v2/xray"
)

// ErrorController responde las rutas y los métodos que no existen. Hace lo mismo
// que customerror de utils_oas, pero con Status numérico, como el resto del API.
type ErrorController struct {
	BaseController
}

func (c *ErrorController) responderError(status int, mensaje string) {
	c.enmascararID()
	c.responder(status, mensaje, nil)
	xray.EndSegment(c.Ctx)
	auditoria.LogRequest(c.Ctx)
}

// Error404 responde cuando la ruta no existe.
func (c *ErrorController) Error404() {
	c.responderError(http.StatusNotFound, "Recurso no encontrado")
}

// Error405 responde cuando la ruta no admite el método.
func (c *ErrorController) Error405() {
	c.responderError(http.StatusMethodNotAllowed, "Método no permitido")
}
