package router

import (
	"net/http"
	"servicio_ia/controllers"
)

func RegistrarRutas() {
	http.HandleFunc("/procesar", controllers.ProcesarTexto)
}
