
# Documentación Técnica del Proyecto


## `Descripción General`

> El Orquestador de Pedimentos es una aplicación de interfaz de línea de
comandos (CLI) interactiva. Su propósito es automatizar la validación de archivos de pedimento aduanero contra múltiples servicios distribuidos.

> La herramienta utiliza el framework **`Bubble Tea`** para una experiencia de usuario, asíncrona y visualmente alineada con una identidad institucional.


### `Instalación y Dependencias`
__Para asegurar el correcto funcionamiento del portapapeles y el renderizado
visual, ejecute:__

```
 go get github.com/spf13/cobra

 go get github.com/charmbracelet/bubbletea

 go get github.com/charmbracelet/bubbles

 go get github.com/charmbracelet/lipgloss

 go get github.com/charmbracelet/glamour

 go get github.com/atotto/clipboard
```

## `Arquitectura de Pestañas (Tabs)`
### `1. Archivos (Directorio)`
> **_FASE 1_** 

Ingreso de la ruta absoluta del directorio. El sistema escanea y lista
todos los archivos disponibles.

> **_FASE 2_** 

**_Selección múltiple_**. Permite marcar/desmarcar archivos manualmente o
mediante búsqueda filtrada. Los archivos seleccionados se conservan incluso
tras realizar múltiples búsquedas.

### `2. Módulos DTA`
Gestión **_CRUD_** de los servicios gRPC a consultar. 

**Permite configurar:**

> __Nombre:__ Etiqueta del módulo.

> __Host:__ Dirección IP/Puerto del servicio.

> __Método:__ Ruta completa del FullMethodName de gRPC. El MethodName se puede encontrar en el archivo con terminacion `_grpc.pb.go` en la variable que termina en `FullMethodName`

### `3. Monitoreo`
> Visualización en tiempo real del procesamiento. Incluye una barra de progreso que avanza proporcionalmente a las respuestas de los archivos. Los resultados pueden ser ordenados y filtrados por nombre de archivo o módulo.

#### Controles de Navegación

| Tecla   | Acción | Contexto |
| ------- |:------------------------:|:--------:|
| 1, 2, 3 | Cambio rápido de pestaña | Global |
| / o f | Activar Buscador / Filtro | Archivos / Monitoreo |
|ENTER | Confirmar / Seleccionar Búsqueda | Buscadores |
|ESPACIO | Marcar/Desmarcar archivo | Tab Archivos |
|a / x | Seleccionar Todos / Ninguno | Tab Archivos |
|p | Disparar Procesamiento por Lote | Global |
|c | Copiar JSON al Portapapeles | Ventana Detalle |
|ESC | Cancelar / Cerrar Modal | General

## Estructura del Proyecto (Modular)

> La lógica se ha dividido para facilitar el mantenimiento bajo estándares SOLID:
> * styles.go : Definición de colores Guinda, Dorado y Verde.
> * model.go : Estado global de la aplicación.
> * tabarchivos.go : Lógica de escaneo y multi-selección.
> * tabmodulos.go : Lógica de gestión de endpoints gRPC.
> * tabresultados.go : Monitoreo y visor Glamour.
> * commands.go : Orquestación concurrente de red.

## Ejecución de Proyecto

>  **go run ./cmd/orquestador**

_© 2026 Sistema de Orquestación de Pruebas_