// @title       DigiRoom API
// @version     1.0
// @description Swagger documentation for DigiRoom API
// @host        localhost:3000
// @BasePath    /v1/
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"github.com/akifkadioglu/starter/app"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	app.Execute()
}
