// router.go
package main

import (
    "github.com/gin-gonic/gin"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
)

type Method string
const (
    MethodGET  Method = "GET"
    MethodPOST Method = "POST"
)

// Node in the tree
type Route struct {
    Path        string
    Method      Method
    Handler     gin.HandlerFunc
    Middlewares []gin.HandlerFunc
    Routes      []Route
}

// Recursively register routes in the Gin group
func register(group *gin.RouterGroup, routes []Route) {
    for _, route := range routes {
        // Recursive check
        if len(route.Routes) > 0 {
            sub := group.Group(route.Path)
            sub.Use(route.Middlewares...)
            register(sub, route.Routes)
            continue
        }
        // Final route
        group.Handle(string(route.Method), route.Path, append(route.Middlewares, route.Handler)...)
    }
}

func setupRouter() *gin.Engine {
    router := gin.Default()
    tree := Route{
        Path: "/",
        Routes: []Route{
            {Path: "register", Method: MethodPOST, Handler: RegisterHandler},
            {Path: "login", Method: MethodPOST, Handler: LoginHandler},
            {Path: "swagger/*any", Method: MethodGET, Handler: ginSwagger.WrapHandler(swaggerFiles.Handler)},
            {
                Path: "messages",
                Middlewares: []gin.HandlerFunc{AuthMiddleware()},
                Routes: []Route{
                    {Method: MethodGET, Path: "", Handler: getMessages},
                },
            },
            {
                Path: "admin",
                Middlewares: []gin.HandlerFunc{AuthMiddleware(), AdminOnly()},
                Routes: []Route{
                    {
                        Path: "users",
                        Routes: []Route{
                            {Method: MethodPOST, Path: "", Handler: CreateUserHandler},
                        },
                    },
                },
            },
        },
    }
    root := router.Group(tree.Path)
    register(root, tree.Routes)
    return router
}