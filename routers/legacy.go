package routers

// LEGACY #435: retirar cuando el MF, gestion_contractual_mid y
// minuta_contractual_mid usen /v1.
//
// Acepta la ruta sin /v1 del servicio en NestJS y la convierte a la nueva antes
// de que Beego resuelva la ruta. Para retirarla basta con borrar este archivo y
// tests/controllers/legacy_test.go.

import (
	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

func init() {
	beego.InsertFilterChain("*", func(siguiente beego.FilterFunc) beego.FilterFunc {
		return func(ctx *context.Context) {
			if u := ctx.Request.URL; u.Path == "/contratistas" || u.Path == "/contratistas/" {
				u.Path, u.RawPath = "/v1/contratistas", ""
				logs.Warn("LEGACY #435: petición a la ruta sin /v1")
			}
			siguiente(ctx)
		}
	})
}
