package controllers

import (
	"encoding/json"
	"net/http"
	"servicio_ia/models"
	"servicio_ia/service"
)

// ProcesarTexto procesa un texto usando IA
//
//	@Summary		Procesar texto
//	@Description	Envía un texto para ser procesado por IA
//	@Accept			json
//	@Produce		json
//	@Param			solicitud	body		models.SolicitudTexto	true	"Texto a procesar"
//	@Success		200			{object}	models.RespuestaTexto
//	@Router			/procesar [post]
func ProcesarTexto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var solicitud models.SolicitudTexto
	err := json.NewDecoder(r.Body).Decode(&solicitud)
	if err != nil || solicitud.Texto == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	canalRespuesta := make(chan string)

	trabajo := models.TrabajoTexto{
		Solicitud: solicitud,
		CanalRespuesta: canalRespuesta,
	}

	service.EncolarTrabajo(trabajo)

	resultado := <-canalRespuesta

	respuesta := models.RespuestaTexto{
		Resultado: resultado,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}
