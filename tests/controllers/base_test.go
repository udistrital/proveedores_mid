package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/server/web"
	"github.com/udistrital/utils_oas/v2/auditoria"

	"github.com/udistrital/proveedores_mid/controllers"
	_ "github.com/udistrital/proveedores_mid/routers"
	"github.com/udistrital/proveedores_mid/services"
)

func TestMain(m *testing.M) {
	// Lo mismo que autorender = false de conf/app.conf y que main.go.
	web.BConfig.WebConfig.AutoRender = false
	auditoria.InitMiddleware()
	web.ErrorController(&controllers.ErrorController{})
	// Arma la cadena de filtros; en el servicio lo hace beego.Run.
	web.BeeApp.Handlers.Init()
	os.Exit(m.Run())
}

type respuesta struct {
	Success *bool
	// Crudos: las pruebas comparan el tipo con que sale cada campo.
	Status  json.RawMessage
	Message string
	Data    json.RawMessage
}

// Datos ficticios con la forma que entregan Ágora y parametros_crud.
const (
	natural    = `{"proveedores":{"proveedor":[{"id_proveedor":"10","numero_documento":"1000000001","tipo_persona":"NATURAL"}]}}`
	juridica   = `{"proveedores":{"proveedor":[{"id_proveedor":"20","numero_documento":"900000001","tipo_persona":"JURIDICA"}]}}`
	contrato1  = `{"vigencia":"2026","numero_contrato":"7","tipo_contrato":{"id":"6","nombre":"CPS"},"estado_contrato":{"id":"4","nombre":"En ejecucion"}}`
	contrato2  = `{"vigencia":"2025","numero_contrato":"3"}`
	conUno     = `{"contratos_personas":{"contrato_persona":[` + contrato1 + `]}}`
	sinNinguno = `{"contratos_personas":{}}`
	persona    = `{"primer_nombre":"ANA","numero_documento":"1000000002"}`
	conPersona = `{"personas_naturales":{"proveedor":[` + persona + `]}}`
	tipos      = `{"Success":true,"Status":"200","Data":[{"Id":6711,"Nombre":"Natural","Activo":false},{"Id":6712,"Nombre":"Jurídica","Activo":false}]}`
)

// Rutas de los recursos en la fuente simulada.
const (
	rutaProveedores    = "/agora/proveedores/"
	rutaContratos      = "/agora/contratos_persona/"
	rutaRepresentantes = "/agora/persona_natural_proveedor/"
)

// fuentes simula Ágora y parametros_crud. Cada recurso responde: un cuerpo con 200, o lo que haga el manejador.
type fuentes struct {
	proveedor, contratos, representante, parametros any

	mu         sync.Mutex
	peticiones []*http.Request
}

func (f *fuentes) recibidas(prefijo string) (rutas []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.peticiones {
		if strings.HasPrefix(p.URL.Path, prefijo) {
			rutas = append(rutas, p.URL.RequestURI())
		}
	}
	return rutas
}

// simular deja el servicio apuntando a las fuentes. Las que no se indiquen responden lo normal.
func simular(t *testing.T, f *fuentes) *fuentes {
	t.Helper()
	porDefecto := func(v *any, cuerpo string) {
		if *v == nil {
			*v = cuerpo
		}
	}
	porDefecto(&f.proveedor, natural)
	porDefecto(&f.contratos, sinNinguno)
	porDefecto(&f.representante, conPersona)
	porDefecto(&f.parametros, tipos)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.peticiones = append(f.peticiones, r)
		f.mu.Unlock()
		var v any = http.HandlerFunc(http.NotFound)
		switch ruta := r.URL.Path; {
		case strings.HasPrefix(ruta, rutaProveedores):
			v = f.proveedor
		case strings.HasPrefix(ruta, rutaContratos):
			v = f.contratos
		case strings.HasPrefix(ruta, rutaRepresentantes):
			v = f.representante
		case ruta == "/parametros/v1/parametro":
			v = f.parametros
		}
		if cuerpo, ok := v.(string); ok {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(cuerpo))
			return
		}
		v.(http.HandlerFunc)(w, r)
	}))
	t.Cleanup(srv.Close)
	configurar(t, map[string]string{
		services.ClaveProveedores:    srv.URL + "/agora",
		services.ClaveParametrosCrud: srv.URL + "/parametros",
		services.ClaveTipoParametro:  "132",
	})
	return f
}

func configurar(t *testing.T, valores map[string]string) {
	t.Helper()
	for clave, valor := range valores {
		if err := web.AppConfig.Set(clave, valor); err != nil {
			t.Fatal(err)
		}
	}
}

// capturarRegistro devuelve una función que lee lo que el servicio dejó en el log.
func capturarRegistro(t *testing.T) func() string {
	t.Helper()
	archivo := filepath.Join(t.TempDir(), "api.log")
	if err := logs.SetLogger(logs.AdapterFile, `{"filename":"`+archivo+`"}`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = logs.GetBeeLogger().DelLogger(logs.AdapterFile) })
	return func() string {
		contenido, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatal(err)
		}
		return string(contenido)
	}
}

func responde(estado int, cuerpo string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(estado)
		_, _ = w.Write([]byte(cuerpo))
	}
}

var noContesta http.HandlerFunc = func(_ http.ResponseWriter, r *http.Request) {
	select {
	case <-r.Context().Done():
	case <-time.After(2 * time.Second):
	}
}

func tiempos(t *testing.T, total, secundaria time.Duration) {
	t.Helper()
	a, b := services.TiempoEspera, services.TiempoEsperaSecundaria
	services.TiempoEspera, services.TiempoEsperaSecundaria = total, secundaria
	t.Cleanup(func() { services.TiempoEspera, services.TiempoEsperaSecundaria = a, b })
}

func solicitar(t *testing.T, metodo, ruta string, encabezados ...string) (int, respuesta) {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, nil)
	for i := 0; i+1 < len(encabezados); i += 2 {
		req.Header.Set(encabezados[i], encabezados[i+1])
	}
	rec := httptest.NewRecorder()
	web.BeeApp.Handlers.ServeHTTP(rec, req)
	var r respuesta
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("%s: la respuesta no es JSON: %v: %s", ruta, err, rec.Body.String())
	}
	return rec.Code, r
}

// comprobar revisa el contrato completo: código, Success y Status numérico. Data se
// compara como JSON, sin importar el orden de las llaves.
func comprobar(t *testing.T, ruta string, codigo int, r respuesta, esperado int, mensaje, data string) {
	t.Helper()
	status, _ := json.Marshal(esperado)
	if codigo != esperado || string(r.Status) != string(status) {
		t.Errorf("%s: se esperaba HTTP y Status %d (número), llegó %d y %s", ruta, esperado, codigo, r.Status)
	}
	if r.Success == nil || *r.Success != (esperado < 400) {
		t.Errorf("%s: Success no corresponde al código %d", ruta, esperado)
	}
	if r.Message != mensaje {
		t.Errorf("%s: se esperaba el mensaje %q, llegó %q", ruta, mensaje, r.Message)
	}
	if ordenado(t, string(r.Data)) != ordenado(t, data) {
		t.Errorf("%s: se esperaba Data %s, llegó %s", ruta, data, r.Data)
	}
}

func ordenado(t *testing.T, s string) string {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		t.Fatalf("no es JSON: %v: %s", err, s)
	}
	b, _ := json.Marshal(v)
	return string(b)
}
