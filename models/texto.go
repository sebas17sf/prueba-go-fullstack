package models

type SolicitudTexto struct {
	Texto string `json:"texto"`
}

type RespuestaTexto struct {
	Resultado string `json:"resultado"`
}

type TrabajoTexto struct {
	Solicitud SolicitudTexto
	CanalRespuesta chan string
}
