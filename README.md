# YourChoice PLUS

Sistema de Gestión de Streaming personalizado desarrollado en **Go (Golang 1.21)** para el Proyecto Integrador de la asignatura **Programación Orientada a Objetos (UIDE — Modalidad en Línea)**.

## Datos del Proyecto

- **Estudiante / Autor:** Thomas Amaru Melo Segura (`thomymelo2007-bit`)
- **Carrera:** Ingeniería en Ciberseguridad — 3er Semestre
- **Institución:** Universidad Internacional del Ecuador (UIDE)
- **Docente:** Carlos Andrés Arévalo Torres
- **Fecha de entrega:** 13 de diciembre de 2026
- **Repositorio:** `https://github.com/thomymelo2007-bit/YourChoicePLUS`

## Objetivo del Programa

Permitir a los usuarios crear planes personalizados de streaming (individuales o familiares) seleccionando series de distintas categorías y niveles de popularidad (`Alta`: $12.00, `Media`: $8.00, `Baja`: $5.00), aplicando reglas automáticas de negocio (límite de 30 series, prevención de duplicados, descuento familiar del 15% y tope mensual máximo de $200.00), tanto desde consola interactiva (`CLI`) como mediante una API RESTful JSON concurrente.

## Decisiones de Diseño y Arquitectura

1. **Paradigma Orientado a Objetos al estilo Go:** El proyecto se diseñó bajo Programación Orientada a Objetos idiomática en Go mediante `structs` encapsulados (`Serie`, `Catalogo`, `PlanPersonalizado`, `PlanFamiliar`), constructores con validación, métodos con receptor de puntero, composición e interfaces implícitas (`CalculadorPlan`), apoyado puntualmente por funciones de orden superior (*closures*) en el paquete `utilidades`.
2. **Separación por paquetes de dominio (`catalogo`, `planes`, `utilidades`, `concurrencia`, `api`):** Desacopla las reglas de negocio de la capa de transporte (CLI y HTTP), facilitando el mantenimiento y las pruebas unitarias sin dependencias externas.
3. **Getters idiomáticos de Go (`ID()`, `Nombre()`, `Genero()`, `Popularidad()`):** Se reemplazó el prefijo `Obtener...` por la convención oficial de *Effective Go*, manteniendo los campos privados y protegiendo la mutación mediante setters validados (`SetNombre`, `SetGenero`, `SetPopularidad`).
4. **Polimorfismo real mediante `CalculadorPlan`:** Además de `PlanPersonalizado`, se incorporó `PlanFamiliar` (por composición de `struct`, con 2 a 5 perfiles y 15% de descuento) implementando la misma interfaz `CalculadorPlan`. Esto permite que la consola (`mostrarDetallePorInterfaz`), la API REST y `CalcularIngresoTotal` procesen ambos tipos de forma uniforme.
5. **Concurrencia segura (`sync.RWMutex`, goroutines, canales y `sync/atomic`):** El catálogo y el mapa de planes soportan peticiones HTTP concurrentes sin condiciones de carrera, mientras `MonitorAuditoria` registra cada evento de forma asíncrona a través de un canal con buffer.
6. **Biblioteca estándar únicamente (`net/http`, `encoding/json`, `testing`, `httptest`):** Garantiza compilación inmediata, cero conflictos de dependencias y compatibilidad total con Go 1.21.
## Integración de las 4 Unidades del Sílabo

| Unidad | Temas Aplicados | Implementación en el Proyecto |
| :--- | :--- | :--- |
| **Unidad 1** | Sintaxis, condicionales, flujo iterativo, funciones y paquetes | `utilidades/precios.go` (`switch`, closures con `GeneradorDescuento`, punteros en `AplicarTopePorReferencia`, función variádica `SumarMontos`) y estructura modular de 5 paquetes. |
| **Unidad 2** | Arrays, Slices, Maps, Structs, Métodos y Constructores | Array fijo `PopularidadesValidas [3]string`, slices `[]*Serie`, maps `idsAgregados map[int]bool` y `planesActivos map[int]CalculadorPlan`, constructores `NuevaSerie`, `NuevoCatalogo`, `NuevoPlan`, `NuevoPlanFamiliar`. |
| **Unidad 3** | Encapsulación, Setters, Manejo de Errores, Interfaces y Polimorfismo | Atributos privados en `Serie` y `PlanPersonalizado`, setters con validación, retorno explícito de `error`, interfaz `CalculadorPlan` implementada por `PlanPersonalizado` y `PlanFamiliar`, y *type switch* en `InspeccionarPlan`. |
| **Unidad 4** | Concurrencia (Goroutines/Canales), Servicios Web REST, JSON y Testing | `concurrencia/auditoria.go` (goroutines, canales `<-chan`/`chan<-`, `WaitGroup`, `atomic`), 13 servicios web JSON en `api/servidor.go` y pruebas automatizadas en `*_test.go` (`testing` + `httptest`). |

## Servicios Web RESTful JSON (13 Endpoints)

| # | Método | Ruta | Descripción |
| :-: | :---: | :--- | :--- |
| 1 | `GET` | `/api/salud` | Estado del servidor, conteo de series, planes y eventos auditados. |
| 2 | `GET` | `/api/series` | Lista el catálogo completo (filtros opcionales `?popularidad=` y `?genero=`). |
| 3 | `POST` | `/api/series` | Crea una nueva serie en el catálogo validando popularidad y duplicados. |
| 4 | `GET` | `/api/series/{id}` | Obtiene el detalle JSON y precio de una serie por su ID numérico. |
| 5 | `PUT` | `/api/series/{id}` | Actualiza una serie usando los setters encapsulados. |
| 6 | `DELETE` | `/api/series/{id}` | Elimina una serie del catálogo por su ID. |
| 7 | `GET` | `/api/planes` | Lista todos los planes activos y calcula el ingreso mensual polimórfico. |
| 8 | `POST` | `/api/planes` | Crea un `PlanPersonalizado` o `PlanFamiliar` (`tipo`, `usuario`, `perfiles`). |
| 9 | `GET` | `/api/planes/{id}` | Muestra el detalle, series, resumen y costo calculado de un plan. |
| 10 | `POST` | `/api/planes/{id}/series` | Agrega una serie del catálogo al plan (`{"serie_id": 1}`). |
| 11 | `DELETE` | `/api/planes/{id}/series/{serie_id}` | Elimina una serie específica de un plan. |
| 12 | `DELETE` | `/api/planes/{id}` | Elimina un plan del sistema. |
| 13 | `GET` | `/api/auditoria` | Consulta la bitácora concurrente de eventos registrados. |

## Cómo Ejecutar el Proyecto

```bash
# 1. Ejecutar todas las pruebas automatizadas
go test -v ./...

# 2. Ejecutar el menú interactivo en consola (CLI)
go run . -cli

# 3. Iniciar el servidor de Servicios Web REST (puerto 8080)
go run .
