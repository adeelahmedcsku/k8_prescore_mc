package main

import (
	"custom/prescore/plugin/config"
	controllers "custom/prescore/plugin/controllers"
	_ "custom/prescore/plugin/docs"
	"custom/prescore/plugin/plugin"
	"os"

	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files" // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger"
	"k8s.io/kubernetes/cmd/kube-scheduler/app"
)

func main() {

	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	router.GET("/login", controllers.ShowLoginPage)
	router.POST("/login", controllers.HandleLogin)

	auth := router.Group("/")
	auth.Use(controllers.AuthRequired)
	{

		auth.GET("/home", controllers.ShowHomePage)
		auth.GET("/config", controllers.ShowConfigPage)
		auth.GET("/data", controllers.ShowDataPage)
		//auth.POST("/update-config", controllers.UpdateConfigHandler)
		//auth.POST("/call-api", controllers.CallAPIHandler)
	}
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// Config endpoints
	router.POST("/update-config", gin.BasicAuth(gin.Accounts{
		"idmg_admin": "idmg_password",
	}), controllers.UpdateConfigHandler)

	router.POST("/call-api", gin.BasicAuth(gin.Accounts{
		"idmg_admin": "idmg_password",
	}), controllers.CallAPIHandler)

	configData, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Fatal(router.Run(configData.Port))

	command := app.NewSchedulerCommand(
		app.WithPlugin(plugin.Name, plugin.New),
	)

	if err := command.Execute(); err != nil {
		os.Exit(1)
	}
	// router := gin.Default()

	// //router.POST("/update-config", controllers.BasicAuthMiddleware, controllers.UpdateConfigHandler)
	// router.POST("/call-api", controllers.CallAPIHandler)

	// router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// log.Fatal(router.Run(":8081"))

}
