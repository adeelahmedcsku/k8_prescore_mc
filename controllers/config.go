package controllers

import (
	"log"
	"net/http"

	config "custom/prescore/plugin/config"

	"github.com/gin-gonic/gin"
)

func ShowConfigPage(c *gin.Context) {
	c.HTML(http.StatusOK, "config.html", nil)
}

// UpdateConfigHandler godoc
// @Summary Update configuration
// @Description Update the API endpoint configuration
// @Accept  json
// @Produce  json
// @Param config body config.Config true "API Endpoint Config"
// @Success 200 {string} string "Configuration updated successfully"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Security BasicAuth
// @Router /update-config [post]
func UpdateConfigHandler(c *gin.Context) {
	log.Println("Starting the updating of the config file....")
	//log.Println(c.Request)

	configData, err := config.LoadConfig("config.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load config"})
		return
	}

	newAPIEndpoint := c.PostForm("api_endpoint")
	log.Println("API endpoint is ......" + c.PostForm("api_endpoint"))

	var newConfig config.Config
	if newAPIEndpoint == "" {
		log.Println("You are calling the endpoint from swagger....")
		if err := c.ShouldBindJSON(&newConfig); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Println("The new config from swagger is API end point is")
		log.Println(newConfig.APIEndpoint)
		newAPIEndpoint = newConfig.APIEndpoint
	}

	configData.APIEndpoint = newAPIEndpoint
	log.Println("saving  config file....")
	if err := config.SaveConfig("config.json", configData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save config"})
		return
	}
	c.HTML(http.StatusOK, "config.html", gin.H{"message": "Configuration updated successfully"})

	//c.JSON(http.StatusOK, gin.H{"message": "Config updated successfully"})
}
