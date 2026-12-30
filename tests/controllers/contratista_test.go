package controllers

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/beego/beego/v2/core/config"
	"github.com/beego/beego/v2/server/web"

	"github.com/udistrital/proveedores_mid/services"
)

const (
	ruta = "/v1/contratistas?id=1000000001"

	encontrado     = "Proveedor Encontrado"
	noEncontrado   = "Proveedor no encontrado"
	sinServicio    = "No fue posible consultar el servicio de proveedores"
	tiempoAgotado  = "El servicio de proveedores no respondió a tiempo"
	idInvalido     = "El id solo admite letras, números y guion, hasta 20 caracteres"
	naturalData    = `{"id_proveedor":"10","numero_documento":"1000000001","tipo_persona":"NATURAL","tipo_persona_id":6711}`
	juridicaData   = `{"id_proveedor":"20","numero_documento":"900000001","tipo_persona":"JURIDICA","tipo_persona_id":6712}`
	juridicaSinID  = `{"id_proveedor":"20","numero_documento":"900000001","tipo_persona":"JURIDICA"}`
	juridicaNormal = `{"proveedor":` + juridicaData + `,"representante":` + persona + `,"contratos":[` + contrato1 + `]}`
)

func TestPersonaNaturalNoLlevaRepresentante(t *testing.T) {
	f := simular(t, &fuentes{contratos: conUno})
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 200, encontrado, `{"proveedor":`+naturalData+`,"contratos":[`+contrato1+`]}`)
	for prefijo, esperadas := range map[string][]string{
		rutaProveedores:    {rutaProveedores + "1000000001"},
		rutaContratos:      {rutaContratos + "1000000001"},
		"/parametros/":     {"/parametros/v1/parametro?query=TipoParametroId:132&limit=0"},
		rutaRepresentantes: nil,
	} {
		if p := f.recibidas(prefijo); !reflect.DeepEqual(p, esperadas) {
			t.Errorf("%s: se esperaba %v, llegó %v", prefijo, esperadas, p)
		}
	}
	for _, p := range f.peticiones {
		if p.Header.Get("Accept") != "application/json" {
			t.Errorf("sin Accept la fuente responde XML; llegó %q", p.Header.Get("Accept"))
		}
	}
}

// Ágora entrega JURIDICA y parametros_crud guarda Jurídica.
func TestPersonaJuridicaLlevaRepresentanteYTipoDePersona(t *testing.T) {
	f := simular(t, &fuentes{proveedor: juridica, contratos: conUno})
	codigo, r := solicitar(t, http.MethodGet, "/v1/contratistas?id=900000001")
	comprobar(t, ruta, codigo, r, 200, encontrado, juridicaNormal)
	if p := f.recibidas(rutaRepresentantes); !reflect.DeepEqual(p, []string{rutaRepresentantes + "20"}) {
		t.Errorf("el representante se busca por id_proveedor; llegó %v", p)
	}
}

func TestElTipoDePersonaSeComparaSinTildesNiMayusculas(t *testing.T) {
	for _, nombre := range []string{"Jurídica", "JURÍDICA", "juridica", " Juridica "} {
		simular(t, &fuentes{proveedor: juridica, contratos: conUno, parametros: `{"Data":[{"Id":6712,"Nombre":"` + nombre + `"}]}`})
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, nombre, codigo, r, 200, encontrado, juridicaNormal)
	}
}

func TestLosCamposPasanIntactosSalvoLosRetirados(t *testing.T) {
	campos := `"numero_documento":1000000001,"tipo_persona":"NATURAL","web":"a&b<c>","nulo":null,"campo_nuevo":{"a":[null,12345678901234567890.10]}`
	simular(t, &fuentes{proveedor: `{"proveedores":{"proveedor":[{` + campos + `,"numero_cuenta_bancaria":"1","tipo_cuenta_bancaria":"AHORROS","id_entidad_bancaria":"2"}]}}`})
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 200, encontrado, `{"proveedor":{`+campos+`,"tipo_persona_id":6711},"contratos":null}`)
}

func TestContratos(t *testing.T) {
	for nombre, caso := range map[string]struct{ fuente, esperado string }{
		"varios: solo el primero":  {`{"contratos_personas":{"contrato_persona":[` + contrato1 + `,` + contrato2 + `]}}`, `[` + contrato1 + `]`},
		"uno solo como objeto":     {`{"contratos_personas":{"contrato_persona":` + contrato1 + `}}`, `[` + contrato1 + `]`},
		"lista vacía":              {`{"contratos_personas":{"contrato_persona":[]}}`, `[]`},
		"sin la llave de la lista": {sinNinguno, `null`},
		"envoltorio nulo":          {`{"contratos_personas":null}`, `null`},
	} {
		t.Run(nombre, func(t *testing.T) {
			simular(t, &fuentes{contratos: caso.fuente})
			codigo, r := solicitar(t, http.MethodGet, ruta)
			comprobar(t, ruta, codigo, r, 200, encontrado, `{"proveedor":`+naturalData+`,"contratos":`+caso.esperado+`}`)
		})
	}
}

func TestVariosProveedoresTomaElPrimeroYAceptaObjetoUnico(t *testing.T) {
	uno := strings.TrimSuffix(strings.TrimPrefix(natural, `{"proveedores":{"proveedor":[`), `]}}`)
	for _, proveedor := range []string{uno, `[` + uno + `,{"id_proveedor":"99"}]`} {
		simular(t, &fuentes{proveedor: `{"proveedores":{"proveedor":` + proveedor + `}}`})
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, proveedor, codigo, r, 200, encontrado, `{"proveedor":`+naturalData+`,"contratos":null}`)
	}
}

func TestNoExisteResponde404SinMasConsultas(t *testing.T) {
	for _, cuerpo := range []string{`{"proveedores":{}}`, `{"proveedores":null}`, `{"proveedores":{"proveedor":null}}`, `{"proveedores":{"proveedor":[]}}`} {
		f := simular(t, &fuentes{proveedor: cuerpo})
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, cuerpo, codigo, r, 404, noEncontrado, "null")
		if n := len(f.peticiones); n != 1 {
			t.Errorf("%s: se esperaba una sola consulta, llegaron %d", cuerpo, n)
		}
	}
}

func TestIDInvalidoResponde400SinLlamarALasFuentes(t *testing.T) {
	f := simular(t, &fuentes{})
	for id, mensaje := range map[string]string{
		"":                          "El id es requerido",
		"?id=":                      "El id es requerido",
		"?id=../../otro":            idInvalido,
		"?id=..%2F..%2Fotro":        idInvalido,
		"?id=1%3Fa%3D1":             idInvalido,
		"?id=1%0A":                  idInvalido,
		"?id=%20":                   idInvalido,
		"?id=%201234567890":         idInvalido,
		"?id=1234567890%20":         idInvalido,
		"?id=AB_123":                idInvalido,
		"?id=AB123*":                idInvalido,
		"?id=ABCDEFGHIJKLMNOPQRSTU": idInvalido,
		"?id=1%202":                 idInvalido,
		"?id=123456789.0":           idInvalido,
		"?id=%C3%B1":                idInvalido,
		"?id=123456789012345678901": idInvalido,
	} {
		codigo, r := solicitar(t, http.MethodGet, "/v1/contratistas"+id)
		comprobar(t, id, codigo, r, 400, mensaje, "null")
	}
	if n := len(f.peticiones); n != 0 {
		t.Errorf("las fuentes recibieron %d peticiones con un id inválido", n)
	}
}

func TestIDValido(t *testing.T) {
	for _, id := range []string{"1", "900000001-7", "AB123456", "12345678901234567890"} {
		f := simular(t, &fuentes{})
		if codigo, _ := solicitar(t, http.MethodGet, "/v1/contratistas?id="+id); codigo != 200 {
			t.Errorf("%s: llegó %d", id, codigo)
		}
		if p := f.recibidas(rutaProveedores); len(p) != 1 || p[0] != rutaProveedores+id {
			t.Errorf("%s: llegó %v", id, p)
		}
	}
}

func TestLaRutaSinV1YaNoResponde(t *testing.T) {
	for _, ruta := range []string{"/contratistas?id=900000001", "/contratistas/?id=900000001", "/contratistas"} {
		f := simular(t, &fuentes{proveedor: juridica})
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, ruta, codigo, r, 404, "Recurso no encontrado", "null")
		if p := f.recibidas("/"); len(p) != 0 {
			t.Errorf("%s: consultó las fuentes %v", ruta, p)
		}
	}
}

func TestFallaDeProveedoresResponde502(t *testing.T) {
	for nombre, fuente := range map[string]any{
		"500":                    responde(500, `{"Fault":{"faultstring":"DATABASE_ERROR en 10.0.0.1"}}`),
		"404":                    responde(404, `{}`),
		"no es JSON":             "OK",
		"XML":                    "<proveedores/>",
		"vacía":                  "",
		"sin envoltorio":         `{"Fault":{}}`,
		"otra forma":             `{"proveedores":"x"}`,
		"no es lista":            `{"proveedores":{"proveedor":"x"}}`,
		"elemento no es objeto":  `{"proveedores":{"proveedor":["x"]}}`,
		"elemento nulo":          `{"proveedores":{"proveedor":[null]}}`,
		"lista en la raíz":       `[]`,
		"respuesta interrumpida": `{"proveedores":{"proveedor":[{"a":`,
	} {
		t.Run(nombre, func(t *testing.T) {
			simular(t, &fuentes{proveedor: fuente})
			codigo, r := solicitar(t, http.MethodGet, ruta)
			comprobar(t, ruta, codigo, r, 502, sinServicio, "null")
		})
	}
}

func TestProveedoresCaidoOSinConfigurarResponde502(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	for _, direccion := range []string{srv.URL, "", "://mal"} {
		simular(t, &fuentes{})
		configurar(t, map[string]string{services.ClaveProveedores: direccion})
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, ruta, codigo, r, 502, sinServicio, "null")
	}
}

// Si falla una consulta secundaria se entrega lo demás, como en el servicio anterior.
func TestFallaDeUnaFuenteSecundaria(t *testing.T) {
	tiempos(t, 5*time.Second, 60*time.Millisecond)
	sinContratos := `{"proveedor":` + juridicaData + `,"representante":` + persona + `,"contratos":null}`
	sinRepresentante := `{"proveedor":` + juridicaData + `,"representante":null,"contratos":[` + contrato1 + `]}`
	sinTipo := `{"proveedor":` + juridicaSinID + `,"representante":` + persona + `,"contratos":[` + contrato1 + `]}`
	for nombre, falla := range map[string]any{"500": responde(500, "{}"), "no es JSON": "x", "otra forma": `{"contratos_personas":7,"personas_naturales":7,"Data":7}`, "no contesta": noContesta} {
		for fuente, caso := range map[string]struct {
			f        *fuentes
			esperado string
		}{
			"contratos":     {&fuentes{contratos: falla}, sinContratos},
			"representante": {&fuentes{contratos: conUno, representante: falla}, sinRepresentante},
			"parametros":    {&fuentes{contratos: conUno, parametros: falla}, sinTipo},
		} {
			t.Run(fuente+" "+nombre, func(t *testing.T) {
				caso.f.proveedor = juridica
				simular(t, caso.f)
				codigo, r := solicitar(t, http.MethodGet, ruta)
				comprobar(t, ruta, codigo, r, 200, encontrado, caso.esperado)
			})
		}
	}
}

func TestRepresentanteOTipoDePersonaSinRegistrar(t *testing.T) {
	simular(t, &fuentes{proveedor: juridica, representante: `{"personas_naturales":{}}`, parametros: `{"Data":[{}]}`})
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 200, encontrado, `{"proveedor":`+juridicaSinID+`,"representante":null,"contratos":null}`)
}

func TestProveedorSinDatosParaLasSecundarias(t *testing.T) {
	f := simular(t, &fuentes{proveedor: `{"proveedores":{"proveedor":[{"web":""}]}}`})
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 200, encontrado, `{"proveedor":{"web":""},"contratos":null}`)
	if n := len(f.peticiones); n != 1 {
		t.Errorf("se esperaba una sola consulta, llegaron %d", n)
	}
}

func TestLasConsultasSecundariasVanEnParalelo(t *testing.T) {
	lenta := func(cuerpo string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(200 * time.Millisecond)
			_, _ = w.Write([]byte(cuerpo))
		}
	}
	simular(t, &fuentes{proveedor: juridica, contratos: lenta(conUno), representante: lenta(conPersona), parametros: lenta(tipos)})
	inicio := time.Now()
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 200, encontrado, juridicaNormal)
	if d := time.Since(inicio); d > 500*time.Millisecond {
		t.Errorf("tardó %s: las consultas no fueron en paralelo", d)
	}
}

func TestProveedoresLentoResponde504(t *testing.T) {
	tiempos(t, 60*time.Millisecond, 60*time.Millisecond)
	for nombre, responder := range map[string]http.HandlerFunc{
		"no contesta": noContesta,
		"se queda a mitad del cuerpo": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"proveedores":{"proveedor":[`))
			w.(http.Flusher).Flush()
			noContesta(w, r)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			simular(t, &fuentes{proveedor: responder})
			codigo, r := solicitar(t, http.MethodGet, ruta)
			comprobar(t, ruta, codigo, r, 504, tiempoAgotado, "null")
		})
	}
}

func TestParametrosToleraBarraFinalYVersion(t *testing.T) {
	for _, sufijo := range []string{"", "/", "/v1", "/v1/"} {
		simular(t, &fuentes{})
		configurar(t, map[string]string{
			services.ClaveParametrosCrud: web.AppConfig.DefaultString(services.ClaveParametrosCrud, "") + sufijo,
		})
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, sufijo, codigo, r, 200, encontrado, `{"proveedor":`+naturalData+`,"contratos":null}`)
	}
}

func TestCadaConsultaVaASuRecursoConYSinBarraFinal(t *testing.T) {
	for _, sufijo := range []string{"", "/"} {
		f := simular(t, &fuentes{proveedor: juridica, contratos: conUno})
		configurar(t, map[string]string{
			services.ClaveProveedores: web.AppConfig.DefaultString(services.ClaveProveedores, "") + sufijo,
		})
		codigo, r := solicitar(t, http.MethodGet, "/v1/contratistas?id=900000001")
		comprobar(t, sufijo, codigo, r, 200, encontrado, juridicaNormal)
		p := f.recibidas("/agora")
		slices.Sort(p)
		esperadas := []string{rutaContratos + "900000001", rutaRepresentantes + "20", rutaProveedores + "900000001"}
		if !reflect.DeepEqual(p, esperadas) {
			t.Errorf("con el sufijo %q se esperaba %v, llegó %v", sufijo, esperadas, p)
		}
	}
}

func TestSinLaBaseResponde502YAvisaAlArrancar(t *testing.T) {
	registro := capturarRegistro(t)
	f := simular(t, &fuentes{})
	configurar(t, map[string]string{services.ClaveProveedores: ""})
	services.AvisarConfiguracionFaltante()
	if s := registro(); strings.Count(s, "falta configurar") != 1 || !strings.Contains(s, "falta configurar "+services.ClaveProveedores) {
		t.Errorf("se esperaba solo el aviso de %s:\n%s", services.ClaveProveedores, s)
	}
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 502, sinServicio, "null")
	if n := len(f.peticiones); n != 0 {
		t.Errorf("no debería consultar las fuentes; llegaron %d peticiones", n)
	}
}

func TestLaConfiguracionLeeLaVariableDeEntorno(t *testing.T) {
	t.Setenv("PROVEEDORES_SERVICE", "http://agora.test/servicio")
	conf, err := config.NewConfig("ini", "../../conf/app.conf")
	if err != nil {
		t.Fatal(err)
	}
	if v := conf.DefaultString(services.ClaveProveedores, ""); v != "http://agora.test/servicio" {
		t.Errorf("llegó %q", v)
	}
}

func TestElRegistroIndicaLaConsultaQueFalloSinLaDireccion(t *testing.T) {
	cortar := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conexion, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conexion.Close()
		}
	})
	recursos := []string{"proveedores", "contratos_persona", "persona_natural_proveedor"}
	for i, recurso := range recursos {
		for nombre, falla := range map[string]http.HandlerFunc{"500": responde(500, "{}"), "conexión cortada": cortar} {
			t.Run(recurso+" "+nombre, func(t *testing.T) {
				f := &fuentes{proveedor: juridica}
				*[]*any{&f.proveedor, &f.contratos, &f.representante}[i] = falla
				simular(t, f)
				registro := capturarRegistro(t)
				codigo, _ := solicitar(t, http.MethodGet, "/v1/contratistas?id=900000001")
				if esperado := map[bool]int{true: 502, false: 200}[i == 0]; codigo != esperado {
					t.Errorf("se esperaba %d, llegó %d", esperado, codigo)
				}
				s := registro()
				for _, otro := range recursos {
					if strings.Contains(s, ": "+otro+": ") != (otro == recurso) {
						t.Errorf("el registro debe nombrar solo %s:\n%s", recurso, s)
					}
				}
				comprobarSinDireccion(t, s)
			})
		}
	}
}

func TestElRegistroNoLlevaLaDireccionSiNoHayConexion(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	for nombre, base := range map[string]string{"puerto cerrado": srv.URL + "/agora", "host inexistente": "http://agora..invalid/agora"} {
		t.Run(nombre, func(t *testing.T) {
			simular(t, &fuentes{})
			configurar(t, map[string]string{services.ClaveProveedores: base})
			registro := capturarRegistro(t)
			codigo, r := solicitar(t, http.MethodGet, ruta)
			comprobar(t, ruta, codigo, r, 502, sinServicio, "null")
			s := registro()
			if !strings.Contains(s, ": proveedores: ") {
				t.Errorf("el registro no nombra el recurso:\n%s", s)
			}
			comprobarSinDireccion(t, s)
		})
	}
}

func comprobarSinDireccion(t *testing.T, registro string) {
	t.Helper()
	for _, parte := range []string{"http://", "127.0.0.1:", "agora..invalid", "/agora"} {
		if strings.Contains(registro, parte) {
			t.Errorf("el registro lleva la dirección (%s):\n%s", parte, registro)
		}
	}
}

func TestElRegistroNoLlevaElDocumentoNiElToken(t *testing.T) {
	leer := capturarRegistro(t)
	simular(t, &fuentes{contratos: responde(500, "{}")})
	solicitar(t, http.MethodGet, ruta)
	simular(t, &fuentes{proveedor: responde(500, "{}")})
	solicitar(t, http.MethodGet, ruta)
	configurar(t, map[string]string{services.ClaveProveedores: "http://127.0.0.1:1"})
	solicitar(t, http.MethodGet, ruta)
	solicitar(t, http.MethodGet, "/contratistas?id=1000000001/")
	solicitar(t, http.MethodGet, "/v1/contratistas?id=123")

	registro := leer()
	if strings.Contains(registro, "1000000001") || strings.Contains(registro, "id=123") {
		t.Errorf("el registro lleva el documento:\n%s", registro)
	}
	if !strings.Contains(registro, "0001") {
		t.Errorf("la auditoría debe conservar el final del documento:\n%s", registro)
	}
}

func TestRutaOMetodoInexistente(t *testing.T) {
	for _, caso := range []struct {
		metodo, ruta string
		codigo       int
		mensaje      string
	}{
		{http.MethodGet, "/v1/no-existe", 404, "Recurso no encontrado"},
		{http.MethodPost, "/v1/contratistas", 404, "Recurso no encontrado"},
		{"OTRO", "/v1/contratistas", 405, "Método no permitido"},
	} {
		codigo, r := solicitar(t, caso.metodo, caso.ruta)
		comprobar(t, caso.metodo+" "+caso.ruta, codigo, r, caso.codigo, caso.mensaje, "null")
	}
}
