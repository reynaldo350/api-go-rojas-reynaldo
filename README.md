# Avance 1: Servidor HTTP y Endpoint GET /recursos en Go

- **Nombre:** Reynaldo David Rojas Romero
- **Cédula:** 31.082.967
- **Modelo de Negocio:** Cartera de Clientes y Créditos SaaS (`Cliente`)

## Descripción

Servidor HTTP nativo desarrollado en Go utilizando los paquetes estándar `net/http` y `encoding/json`. El servidor escucha de forma local en el puerto `8080` y expone el endpoint `GET /recursos` para devolver una lista de clientes precargados en formato JSON.

## Cómo ejecutar el proyecto localmente

1. Abrir una terminal en la carpeta raíz del proyecto (`api-recursos-go`).
2. Ejecutar el servidor con el siguiente comando:
   ```bash
   go run main.go