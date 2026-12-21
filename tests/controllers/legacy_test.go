package controllers

// LEGACY #435: borrar junto con routers/legacy.go.

import (
	"net/http"
	"testing"
)

func TestRutaAnterior(t *testing.T) {
	for _, r := range []string{"/contratistas?id=900000001", "/contratistas/?id=900000001"} {
		simular(t, &fuentes{proveedor: juridica, contratos: conUno})
		codigo, resp := solicitar(t, http.MethodGet, r)
		comprobar(t, r, codigo, resp, 200, encontrado, juridicaNormal)
	}
}

func TestRutaAnteriorTambienValida(t *testing.T) {
	simular(t, &fuentes{})
	codigo, r := solicitar(t, http.MethodGet, "/contratistas")
	comprobar(t, "/contratistas", codigo, r, 400, "El id es requerido", "null")
	codigo, r = solicitar(t, http.MethodGet, "/contratistas?id=../../otro")
	comprobar(t, "/contratistas", codigo, r, 400, idInvalido, "null")
}

func TestSoloSeConvierteLaRutaDeContratistas(t *testing.T) {
	for _, ruta := range []string{"/contratistasx", "/contratistas/1", "/otra/contratistas"} {
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, ruta, codigo, r, 404, "Recurso no encontrado", "null")
	}
}
