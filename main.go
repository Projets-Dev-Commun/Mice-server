package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// structure of a message
type message struct {
	ID          string `json:"id"`
	Message     string `json:"msg"`
	Source      string `json:"src"`
	Destination string `json:"dst"`
}

// dataset just as exemple to test endpoints
var messages = []message{
	{ID: "1", Message: "Hola chef! Comment ca va?", Source: "chef", Destination: "CHEF"},
	{ID: "2", Message: "Hola chef, ca va bieng et toi?", Source: "chef", Destination: "CHEF"},
	{ID: "3", Message: "Ca roule!", Source: "chef", Destination: "CHEF"},
}

func getMessages(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, messages)
}

func main() {
	if err := generateOrLoadKeys(); err != nil {
        panic("ECDSA key: " + err.Error())
    }

    router := gin.Default()

    // Routes publiques
    router.POST("/register", RegisterHandler)
    router.POST("/login", LoginHandler)

    // Routes protégées — AuthMiddleware appliqué au groupe
    protected := router.Group("/")
    protected.Use(AuthMiddleware())
    {
        protected.GET("/messages", getMessages)
    }

	router.Run("localhost:4242")
}
