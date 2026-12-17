// @APIVersion 1.0.0
// @Title proveedores_mid
// @Description API MID de proveedores (ARGO): consulta los contratistas en Ágora
// @Contact computo@udistrital.edu.co
// @License GPL-3.0
// @LicenseUrl https://www.gnu.org/licenses/gpl-3.0.html
package routers

import (
	"github.com/udistrital/proveedores_mid/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	ns := beego.NewNamespace("/v1",

		beego.NSNamespace("/contratistas",
			beego.NSInclude(
				&controllers.ContratistaController{},
			),
		),
	)
	beego.AddNamespace(ns)
}
