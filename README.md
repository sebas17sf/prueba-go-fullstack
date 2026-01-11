# Servicio IA

Este proyecto es un servicio web desarrollado en Go que procesa texto utilizando la API de OpenAI. Implementa una cola de trabajos para manejar solicitudes concurrentes y proporciona documentación de API con Swagger.

## Requisitos Previos

- Go 1.21 o superior
- Docker y Docker Compose (opcional, para ejecución contenerizada)
- Una clave API válida de OpenAI

## Instalación

1. Clona el repositorio:
   ```
   git clone https://github.com/sebas17sf/prueba-go-fullstack
   cd servicio_ia
   ```

2. Instala las dependencias de Go:
   ```
   go mod tidy
   ```

## Configuración

1. Crea un archivo `.env` en la raíz del proyecto con tu clave API de OpenAI:
   ```
   CLAVE_IA=tu_clave_api_de_openai_aqui
   ```
## Ejecución

### Opción 1: Ejecutar localmente

1. Asegúrate de tener Go instalado y las dependencias descargadas.
2. Ejecuta el servicio:
   ```
   go run .
   ```
3. El servicio estará disponible en `http://localhost:8080`.

### Opción 2: Usar Docker

1. Asegúrate de tener Docker y Docker Compose instalados.
2. Establece la variable de entorno `CLAVE_IA`:
   ```
   export CLAVE_IA=tu_clave_api_de_openai_aqui
   ```
   O crea un archivo `.env` en el directorio del proyecto.

3. Construye y ejecuta con Docker Compose:
   ```
   docker-compose up --build
   ```
4. El servicio estará disponible en `http://localhost:8080`.

## Pruebas

### Documentación de la API

Accede a la documentación interactiva de Swagger en:
```
http://localhost:8080/swagger/
```

### Probar el Endpoint

El servicio tiene un endpoint principal:

- **POST /procesar**: Procesa un texto con IA.

#### Ejemplo de solicitud

Usa curl o una herramienta como Postman:

```bash
curl -X POST http://localhost:8080/procesar \
  -H "Content-Type: application/json" \
  -d '{"texto": "Hola, ¿cómo estás?"}'
```

#### Respuesta esperada

```json
{
  "resultado": "Respuesta generada por la IA"
}
```

### Validaciones

- El endpoint solo acepta solicitudes POST.
- El cuerpo debe ser JSON válido con el campo "texto".
- Si falta el campo "texto" o está vacío, devuelve un error 400.
- Si el método no es POST, devuelve un error 405.

## Arquitectura

- **main.go**: Punto de entrada, carga configuración y inicia el servidor.
- **router/router.go**: Define las rutas de la API.
- **controllers/controlador_texto.go**: Maneja las solicitudes del endpoint.
- **service/servicio_ia.go**: Implementa la lógica de la cola de trabajos y llamadas a la API de OpenAI.
- **models/texto.go**: Define los structs para solicitudes y respuestas.
