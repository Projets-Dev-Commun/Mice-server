package main

import (
	_ "mice/server/docs"
)

const (
    ServerAddress string = "localhost:4242"
)

// @title           Mice Server API
// @version         1.0
// @host            localhost:4242
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT Authorization header using the Bearer scheme. Example: "Bearer {token}"
func main() {
	if err := generateOrLoadKeys(); err != nil {
        panic("ECDSA key: " + err.Error())
    }
    router := setupRouter()
    router.Run(ServerAddress)
}
