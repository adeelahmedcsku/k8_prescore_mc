package controllers

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	config "custom/prescore/plugin/config"
	models "custom/prescore/plugin/models"

	"github.com/gin-gonic/gin"
)

// CallAPIHandler godoc
// @Summary Call third-party API
// @Description Calls the third-party API with the given payload and saves the response to a file
// @Accept  json
// @Produce  json
// @Param payload body models.RequestPayload true "Request Payload"
// @Success 200 {string} string "API called and response saved successfully"
// @Failure 400 {string} string "Bad Request"
// @Failure 500 {string} string "Internal Server Error"
// @Router /call-api [post]
func CallAPIHandler(c *gin.Context) {
	configData, err := config.LoadConfig("config.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load config"})
		return
	}

	var payload models.RequestPayload
	log.Println("The Payload we need to send......")
	log.Println(payload)
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	jsonData, err := json.Marshal(payload)
	log.Println("The Payload json data......")
	log.Println(jsonData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal payload"})
		return
	}
	log.Println("Calling the remote API......")
	log.Println("The End Point API: " + configData.APIEndpoint)
	resp, err := http.Post(configData.APIEndpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to call API"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read API response"})
		return
	}
	log.Println("Response data is ......")
	log.Println(string(body))

	response := models.APIResponse{
		ID:           time.Now().Unix(),
		Response:     string(body),
		ResponseTime: time.Now(),
		ConfigURL:    configData.APIEndpoint,
	}
	log.Println("Response Saving in file response json is ......")
	log.Println(response)

	if err := saveResponse("response.json", response); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save response"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func saveResponse(filePath string, response models.APIResponse) error {
	log.Println("Opening file response json  ......")
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	log.Println("Unmarshing file response json ......")
	responseData, err := json.Marshal(response)
	if err != nil {
		return err
	}
	log.Println("Appending the respones data in  file response json  ......")
	if _, err := file.Write(append(responseData, '\n')); err != nil {
		return err
	}

	return nil
}
