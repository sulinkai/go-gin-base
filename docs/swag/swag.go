package swag

import (
	"inuang/config"
	_ "inuang/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Register 注册Swagger路由
// 运行时会检查 GIN_MODE，仅在 debug 模式下生效
func Register(router *gin.Engine) {
	if config.Config.GinMode != "debug" {
		return
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.PersistAuthorization(true),
	))
}
