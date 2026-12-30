// Package services consulta los contratistas en Ágora y el tipo de persona en
// parametros_crud.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

// Claves de conf/app.conf.
const (
	ClaveProveedores    = "ProveedoresService"
	ClaveParametrosCrud = "EndpParametrosCrud"
	ClaveTipoParametro  = "TipoParametroId"
)

// Recursos de Ágora, relativos a ClaveProveedores.
const (
	recursoProveedores    = "proveedores"
	recursoContratos      = "contratos_persona"
	recursoRepresentantes = "persona_natural_proveedor"
)

// ErrNoEncontrado indica que Ágora no tiene un proveedor con ese documento.
var ErrNoEncontrado = errors.New("proveedor no encontrado")

// Tiempos máximos: el de toda la consulta y el de cada fuente secundaria.
var (
	TiempoEspera           = 30 * time.Second
	TiempoEsperaSecundaria = 10 * time.Second
)

// camposRetirados son campos del proveedor que ningún consumidor usa.
var camposRetirados = []string{"numero_cuenta_bancaria", "tipo_cuenta_bancaria", "id_entidad_bancaria"}

// Contratista es lo que se entrega en Data. Los datos van crudos, para no perder
// ni renombrar campos de la fuente.
type Contratista struct {
	Proveedor map[string]json.RawMessage `json:"proveedor"`
	// Solo en persona jurídica: null si no se encontró.
	Representante json.RawMessage `json:"representante,omitempty"`
	// Solo el primer contrato que entrega la fuente. Es null si la persona no
	// tiene contratos o si no se pudieron consultar.
	Contratos []json.RawMessage `json:"contratos"`
}

// ConsultarContratista busca el proveedor en Ágora y lo completa en paralelo con
// su contrato, el id de su tipo de persona y, si es persona jurídica, su
// representante. Si una de estas tres consultas falla, se entrega lo demás.
func ConsultarContratista(ctx context.Context, documento string) (*Contratista, error) {
	ctx, cancelar := context.WithTimeout(sinToken(ctx), TiempoEspera)
	defer cancelar()

	proveedores, err := consultarAgora(ctx, recursoProveedores, "proveedores", "proveedor", documento)
	if err != nil {
		return nil, err
	}
	if len(proveedores) == 0 {
		return nil, ErrNoEncontrado
	}
	var proveedor map[string]json.RawMessage
	if err := json.Unmarshal(proveedores[0], &proveedor); err != nil || proveedor == nil {
		return nil, fmt.Errorf("%s: el proveedor no es un objeto", recursoProveedores)
	}

	resultado := &Contratista{Proveedor: proveedor}
	tipoPersona := texto(proveedor["tipo_persona"])
	numeroDocumento, idProveedor := texto(proveedor["numero_documento"]), texto(proveedor["id_proveedor"])
	var tipoPersonaID json.RawMessage

	// Cada consulta escribe en una variable distinta.
	var grupo sync.WaitGroup
	completar := func(consulta func(context.Context) error) {
		grupo.Add(1)
		go func() {
			defer grupo.Done()
			ctx, cancelar := context.WithTimeout(ctx, TiempoEsperaSecundaria)
			defer cancelar()
			if err := consulta(ctx); err != nil {
				logs.Error("contratista incompleto: %v", err)
			}
		}()
	}
	completar(func(ctx context.Context) error {
		contratos, err := consultarAgora(ctx, recursoContratos, "contratos_personas", "contrato_persona", numeroDocumento)
		resultado.Contratos = contratos[:min(len(contratos), 1)]
		return err
	})
	completar(func(ctx context.Context) (err error) {
		tipoPersonaID, err = consultarTipoPersona(ctx, tipoPersona)
		return err
	})
	if normalizar(tipoPersona) == "juridica" {
		resultado.Representante = json.RawMessage("null")
		completar(func(ctx context.Context) error {
			representantes, err := consultarAgora(ctx, recursoRepresentantes, "personas_naturales", "proveedor", idProveedor)
			if len(representantes) > 0 {
				resultado.Representante = representantes[0]
			}
			return err
		})
	}
	grupo.Wait()

	for _, campo := range camposRetirados {
		delete(proveedor, campo)
	}
	if tipoPersonaID != nil {
		proveedor["tipo_persona_id"] = tipoPersonaID
	}
	return resultado, nil
}

// AvisarConfiguracionFaltante deja en el log las variables sin configurar: el
// servicio arranca, pero responde 502 o entrega el contratista incompleto.
func AvisarConfiguracionFaltante() {
	for _, clave := range []string{ClaveProveedores, ClaveParametrosCrud, ClaveTipoParametro} {
		if beego.AppConfig.DefaultString(clave, "") == "" {
			logs.Error("falta configurar %s (ver conf/app.conf)", clave)
		}
	}
}

// consultarAgora llama a {base}/{recurso}/{parametro} y saca la lista de
// {"<envoltorio>": {"<elemento>": [...]}}. Devuelve nil si la fuente no trae el
// elemento y una lista vacía si lo trae vacío. Los errores nombran el recurso.
func consultarAgora(ctx context.Context, recurso, envoltorio, elemento, parametro string) ([]json.RawMessage, error) {
	if parametro == "" {
		return nil, fmt.Errorf("%s: el proveedor no trae el dato para consultar", recurso)
	}
	base, err := direccion(ClaveProveedores)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", recurso, err)
	}
	var cuerpo map[string]json.RawMessage
	if err := obtener(ctx, recurso, base+"/"+recurso+"/"+url.PathEscape(parametro), &cuerpo); err != nil {
		return nil, err
	}
	contenido, ok := cuerpo[envoltorio]
	if !ok {
		return nil, fmt.Errorf("%s: la respuesta no trae %s", recurso, envoltorio)
	}
	var elementos map[string]json.RawMessage
	if err := json.Unmarshal(contenido, &elementos); err != nil {
		return nil, fmt.Errorf("%s: %s no tiene la forma esperada", recurso, envoltorio)
	}
	lista, err := comoLista(elementos[elemento])
	if err != nil {
		return nil, fmt.Errorf("%s: %s no es una lista", recurso, elemento)
	}
	return lista, nil
}

var terminaEnVersion = regexp.MustCompile(`/v[0-9]+$`)

// consultarTipoPersona busca en parametros_crud el id del tipo de persona. Compara
// los nombres normalizados: Ágora entrega JURIDICA y el parámetro es Jurídica.
func consultarTipoPersona(ctx context.Context, tipo string) (json.RawMessage, error) {
	if tipo == "" {
		return nil, errors.New("el proveedor no trae tipo_persona")
	}
	base, err := direccion(ClaveParametrosCrud)
	if err != nil {
		return nil, err
	}
	if !terminaEnVersion.MatchString(base) {
		base += "/v1"
	}
	tipoParametro, err := direccion(ClaveTipoParametro)
	if err != nil {
		return nil, err
	}
	var respuesta struct {
		Data []struct {
			Id     json.RawMessage
			Nombre string
		}
	}
	recurso := base + "/parametro?query=TipoParametroId:" + url.QueryEscape(tipoParametro) + "&limit=0"
	if err := obtener(ctx, ClaveParametrosCrud, recurso, &respuesta); err != nil {
		return nil, err
	}
	for _, p := range respuesta.Data {
		if normalizar(p.Nombre) == normalizar(tipo) && p.Id != nil {
			return p.Id, nil
		}
	}
	return nil, fmt.Errorf("%s: no hay un parámetro para el tipo de persona %q", ClaveParametrosCrud, tipo)
}

// direccion lee un valor obligatorio de conf/app.conf, sin barra final.
func direccion(clave string) (string, error) {
	valor := strings.TrimRight(beego.AppConfig.DefaultString(clave, ""), "/")
	if valor == "" {
		return "", fmt.Errorf("falta configurar %s", clave)
	}
	return valor, nil
}
