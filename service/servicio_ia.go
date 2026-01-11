package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"servicio_ia/models"
)

var cola chan models.TrabajoTexto

func IniciarCola() {
	cola = make(chan models.TrabajoTexto, 20)
	for i := 0; i < 4; i++ {
		go trabajador()
	}
}

func EncolarTrabajo(trabajo models.TrabajoTexto) {
	cola <- trabajo
}

func trabajador() {
	for trabajo := range cola {
		resultado := llamarIA(trabajo.Solicitud.Texto)
		trabajo.CanalRespuesta <- resultado
	}
}

func llamarIA(texto string) string {
	clave := os.Getenv("CLAVE_IA")

	cuerpo := map[string]interface{}{
		"model": "gpt-3.5-turbo",
		"messages": []map[string]string{
			{
				"role": "user",
				"content": texto,
			},
		},
	}

	datos, _ := json.Marshal(cuerpo)

	peticion, _ := http.NewRequest(
		"POST",
		"https://api.openai.com/v1/chat/completions",
		bytes.NewBuffer(datos),
	)

	peticion.Header.Set("Authorization", "Bearer "+clave)
	peticion.Header.Set("Content-Type", "application/json")

	cliente := &http.Client{}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return ""
	}
	defer respuesta.Body.Close()

	var resultado map[string]interface{}
	json.NewDecoder(respuesta.Body).Decode(&resultado)

	elecciones := resultado["choices"].([]interface{})
	mensaje := elecciones[0].(map[string]interface{})
	contenido := mensaje["message"].(map[string]interface{})

	return contenido["content"].(string)
}
