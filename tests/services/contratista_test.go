package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/beego/beego/v2/server/web"

	"github.com/udistrital/proveedores_mid/services"
)

func apuntar(t *testing.T, responder http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(responder)
	t.Cleanup(srv.Close)
	for _, clave := range []string{services.ClaveProveedores, services.ClaveContratosPersona, services.ClaveRepresentante, services.ClaveParametrosCrud} {
		if err := web.AppConfig.Set(clave, srv.URL); err != nil {
			t.Fatal(err)
		}
	}
	if err := web.AppConfig.Set(services.ClaveTipoParametro, "132"); err != nil {
		t.Fatal(err)
	}
}

const todas = `{"proveedores":{"proveedor":[{"numero_documento":"1","id_proveedor":"2","tipo_persona":"JURIDICA"}]},"contratos_personas":{},"personas_naturales":{},"Data":[]}`

// auditoria.InitMiddleware deja el token en el contexto con la clave
// "Authorization", y request.GetWithContext de utils_oas lo reenvía.
func TestElTokenNoSeReenviaALasFuentes(t *testing.T) {
	var llamadas atomic.Int32
	apuntar(t, func(w http.ResponseWriter, r *http.Request) {
		llamadas.Add(1)
		if v, ok := r.Header["Authorization"]; ok {
			t.Errorf("la fuente recibió Authorization: %v", v)
		}
		_, _ = w.Write([]byte(todas))
	})
	//nolint:staticcheck // la misma clave que usa utils_oas
	ctx := context.WithValue(context.Background(), "Authorization", "Bearer prueba")
	if _, err := services.ConsultarContratista(ctx, "1"); err != nil {
		t.Error(err)
	}
	if n := llamadas.Load(); n != 4 {
		t.Errorf("se esperaban 4 llamadas, llegaron %d", n)
	}
}

// Aunque el controlador ya valida, el servicio no deja salir de la ruta del recurso.
func TestElDocumentoSeEscapa(t *testing.T) {
	apuntar(t, func(w http.ResponseWriter, r *http.Request) {
		if ruta := r.URL.EscapedPath(); ruta != "/..%2F..%2Fotro%3Fa=1" {
			t.Errorf("ruta inesperada: %s", ruta)
		}
		_, _ = w.Write([]byte(`{"proveedores":{}}`))
	})
	if _, err := services.ConsultarContratista(context.Background(), "../../otro?a=1"); err != services.ErrNoEncontrado {
		t.Error(err)
	}
}

func TestSinTipoParametroSeEntregaLoDemas(t *testing.T) {
	apuntar(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(todas)) })
	_ = web.AppConfig.Set(services.ClaveTipoParametro, "")
	services.AvisarConfiguracionFaltante() // solo deja el aviso en el log
	c, err := services.ConsultarContratista(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if _, hay := c.Proveedor["tipo_persona_id"]; hay {
		t.Error("no debería traer tipo_persona_id")
	}
}
