// Package main Servicio IA
//
//	@title			Servicio IA API
//	@version		1.0
//	@description	API para procesar texto con IA
//	@host			localhost:8080
//	@BasePath		/
package main

import (
	"net/http"
	"servicio_ia/router"
	"servicio_ia/service"

	"github.com/joho/godotenv"
	_ "servicio_ia/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	godotenv.Load()
	service.IniciarCola()
	router.RegistrarRutas()
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)
	http.ListenAndServe(":8080", nil)
}
