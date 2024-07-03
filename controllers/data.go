package controllers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"

	models "custom/prescore/plugin/models"

	"github.com/gin-gonic/gin"
)

func ShowDataPage(c *gin.Context) {
	log.Println("Start reading the response file.....")
	responses, err := loadResponses("response.json")
	log.Println("Responses from file.....")
	log.Println(responses)

	if err != nil {
		c.HTML(http.StatusInternalServerError, "data.html", gin.H{"error": "Failed to load responses"})
		return
	}

	sort.Slice(responses, func(i, j int) bool {
		return responses[i].ResponseTime.After(responses[j].ResponseTime)
	})
	log.Println("Sending responses to html file")
	c.HTML(http.StatusOK, "data.html", gin.H{"responses": responses})
}

func loadResponses(filePath string) ([]models.APIResponse, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var responses []models.APIResponse
	lines := bytes.Split(file, []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		var response models.APIResponse
		if err := json.Unmarshal(line, &response); err != nil {
			return nil, err
		}
		responses = append(responses, response)
	}

	return responses, nil
}
