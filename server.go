package main

import (
	"github.com/labstack/echo/v4"
	"github.com/vineet1202/go-echo-server/routes"
)

func main() {
	e := echo.New()
	e.GET("/health-check", HealthCheckHandler)
	routes.RegisterPostRoutes(e)
	e.Logger.Fatal(e.Start(":1323"))
}