package controllers

import (
	"log"
	"net/http"

	config "custom/prescore/plugin/config"
	models "custom/prescore/plugin/models"

	"github.com/gin-gonic/gin"
)

func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func ShowHomePage(c *gin.Context) {
	c.HTML(http.StatusOK, "home.html", gin.H{})
}

func HandleLogin(c *gin.Context) {
	var user models.User
	if err := c.ShouldBind(&user); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{"error": "Invalid form data"})
		return
	}
	log.Println("The user object is", user)
	configData, err := config.LoadConfig("config.json")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{"error": "Failed to load config"})
		return
	}

	if user.Username == configData.Username && user.Password == configData.Password {
		log.Println("Setting the cookie ......")
		c.SetCookie(configData.CookieName, configData.CookieValue, configData.CookieMaxAge, configData.CookiePath, "", false, true)
		log.Println("The cookie is.....")

		c.Redirect(http.StatusFound, "/home")
	} else {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{"error": "Invalid credentials"})
	}
}

func AuthRequired(c *gin.Context) {
	configData, err := config.LoadConfig("config.json")
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		c.Abort()
		return
	}

	if cookie, err := c.Cookie(configData.CookieName); err != nil || cookie != configData.CookieValue {
		c.Redirect(http.StatusFound, "/login")
		c.Abort()
		return
	}
	c.Next()
}
