package handler

import (
	"github.com/Projets-Dev-Commun/Mice-server/internal/utils"
	"github.com/gin-gonic/gin"
)

// structure of a message
type Message struct {
	ID          string `json:"id"`
	Message     string `json:"msg"`
	Source      string `json:"src"`
	Destination string `json:"dst"`
}

// dataset just as exemple to test endpoints
var messages = []Message{
	{ID: "1", Message: "Hola chef! Comment ca va?", Source: "chef", Destination: "CHEF"},
	{ID: "2", Message: "Hola chef, ca va bieng et toi?", Source: "chef", Destination: "CHEF"},
	{ID: "3", Message: "Ca roule!", Source: "chef", Destination: "CHEF"},
}

// getMessages godoc
//
// @Summary      Get all messages (JWT required)
// @Description  Return all messages
// @Tags         message
// @Produce      json
// @Success      200  {object}   []Message
// @Security     BearerAuth
// @Router       /messages [get]
func GetMessages(c *gin.Context) {
	utils.HTTPResponse.Success(c, utils.HTTPSucOK, messages)
}
