package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/udistrital/utils_oas/v2/request"
)

// ErrTiempoAgotado indica que una fuente no respondió a tiempo.
var ErrTiempoAgotado = errors.New("la fuente no respondió a tiempo")

// obtener hace el GET a una fuente. Los errores llevan su nombre y la causa.
func obtener(ctx context.Context, fuente, direccion string, destino any) error {
	_, err := request.GetWithContext(ctx, direccion, destino)
	if err == nil {
		return nil
	}
	var errRed net.Error
	agotado := errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &errRed) && errRed.Timeout())
	var errURL *url.Error
	if errors.As(err, &errURL) {
		err = errURL.Err
	}
	// Deja solo la causa del error de red.
	var errConexion *net.OpError
	if errors.As(err, &errConexion) {
		err = errConexion.Err
	}
	var errDNS *net.DNSError
	if errors.As(err, &errDNS) {
		err = errors.New(errDNS.Err)
	}
	if agotado {
		return fmt.Errorf("%s: %w: %w", fuente, ErrTiempoAgotado, err)
	}
	return fmt.Errorf("%s: %w", fuente, err)
}

// comoLista acepta lo que WSO2 entrega: una lista, un solo objeto o nada.
func comoLista(valor json.RawMessage) ([]json.RawMessage, error) {
	valor = bytes.TrimSpace(valor)
	if len(valor) == 0 || string(valor) == "null" {
		return nil, nil
	}
	if valor[0] == '{' {
		return []json.RawMessage{valor}, nil
	}
	var lista []json.RawMessage
	err := json.Unmarshal(valor, &lista)
	return lista, err
}

// texto lee un campo que puede venir como texto o como número.
func texto(valor json.RawMessage) string {
	var s string
	if json.Unmarshal(valor, &s) == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	_ = json.Unmarshal(valor, &n)
	return n.String()
}

var sinTildes = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u")

// normalizar quita tildes, mayúsculas y espacios sobrantes para comparar nombres.
func normalizar(s string) string {
	return sinTildes.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// sinToken oculta el token que auditoria deja en el contexto, porque
// request.GetWithContext lo reenvía y las fuentes no deben recibirlo.
func sinToken(ctx context.Context) context.Context {
	//nolint:staticcheck // utils_oas usa esta misma clave de tipo string
	return context.WithValue(ctx, "Authorization", "")
}
