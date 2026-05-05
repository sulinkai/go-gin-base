package main

import (
	appsInuangRouters "inuang/apps/api/routes"
	appsInuangService "inuang/apps/api/services"
	"inuang/config"
	"inuang/core"
	"inuang/core/response"
	genRouters "inuang/generator/routers"
	gen "inuang/generator/service"
	"inuang/middleware"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"time"

	"inuang/docs/swag"

	"github.com/gin-gonic/gin"
)

// initDI 初始化DI
func initDI() {
	regFunctions := appsInuangService.InitFunctions
	regFunctions = append(regFunctions, gen.InitFunctions...)
	regFunctions = append(regFunctions, core.GetDB)
	for i := 0; i < len(regFunctions); i++ {
		if err := core.ProvideForDI(regFunctions[i]); err != nil {
			log.Fatalln(err)
		}
	}
}

// initRouter 初始化router
func initRouter() *gin.Engine {
	// 初始化gin
	gin.SetMode(config.Config.GinMode)
	router := gin.New()
	// 设置静态路径
	router.Static(config.Config.PublicPrefix, config.Config.UploadDirectory)
	router.Static(config.Config.StaticPath, config.Config.StaticDirectory)
	// 设置中间件
	router.Use(gin.Logger(), middleware.Cors(), middleware.ErrorRecover())
	// 演示模式
	if config.Config.DisallowModify {
		router.Use(middleware.ShowMode())
	}
	// 特殊异常处理
	router.NoMethod(response.NoMethod)
	router.NoRoute(response.NoRoute)

	// 注册Swagger路由
	swag.Register(router)

	// 注册API路由
	group := router.Group("/api", middleware.TokenAuth())

	routers := appsInuangRouters.InitRouters[:]
	routers = append(routers, genRouters.InitRouters...)
	for i := 0; i < len(routers); i++ {
		core.RegisterGroup(group, routers[i])
	}
	return router
}

// initServer 初始化server
func initServer(router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:           ":" + strconv.Itoa(config.Config.ServerPort),
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
}

// @title api API文档
// @version 1.0
// @description api Go后端API文档
// @termsOfService http://127.0.0.1:9999/
// @contact.name API支持
// @contact.url http://127.0.0.1:9999/
// @contact.email 607956@qq.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host 127.0.0.1:9999
// @BasePath /api
// @Schemes http https
// @securityDefinitions.apikey TokenAuth
// @in header
// @name token
func main() {
	// 刷新日志缓冲
	defer core.Logger.Sync()
	// 程序结束前关闭数据库连接
	if core.GetDB() != nil {
		db, _ := core.GetDB().DB()
		defer db.Close()
	}
	//init docs
	initDocs()

	// 初始化DI
	initDI()
	// 初始化router
	router := initRouter()
	// 初始化server
	s := initServer(router)
	// 运行服务
	log.Fatalln(s.ListenAndServe().Error())
}

func initDocs() {
	if config.Config.GinMode != "debug" {
		return
	}
	cmd := exec.Command("swag", "init")
	cmd.Dir = "."
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("swag init执行失败: %v, 输出: %s", err, output)
		return
	}
	log.Printf("swag init执行成功: %s", output)
}
