package utilidades

import (
	"errors"
	"fmt"
)

// PopularidadesValidas es un array de tamano fijo (Unidad 2: Arrays)
// con los niveles de popularidad aceptados por YourChoice PLUS.
var PopularidadesValidas = [3]string{"Alta", "Media", "Baja"}

// EsPopularidadValida verifica si una categoria existe dentro del array fijo.
func EsPopularidadValida(popularidad string) bool {
	for _, p := range PopularidadesValidas {
		if p == popularidad {
			return true
		}
	}
	return false
}

// ObtenerPrecio calcula el costo individual de una serie segun su popularidad.
// Retorna un error si la popularidad ingresada no coincide con las categorias validas.
func ObtenerPrecio(popularidad string) (float64, error) {
	switch popularidad {
	case "Alta":
		return 12.0, nil
	case "Media":
		return 8.0, nil
	case "Baja":
		return 5.0, nil
	default:
		return 0, errors.New("popularidad no valida: debe ser Alta, Media o Baja")
	}
}

// GeneradorDescuento es una funcion de orden superior que retorna un closure (Unidad 1: Tipos de Funciones).
// Encapsula un porcentaje de descuento reutilizable (por ejemplo, 15% para Plan Familiar).
func GeneradorDescuento(porcentaje float64) func(float64) float64 {
	return func(subtotal float64) float64 {
		if porcentaje <= 0 || porcentaje >= 100 {
			return subtotal
		}
		return subtotal * (1.0 - porcentaje/100.0)
	}
}

// AplicarTopePorReferencia ajusta un monto mediante puntero si supera el tope maximo permitido.
func AplicarTopePorReferencia(total *float64, tope float64) {
	if total != nil && *total > tope {
		*total = tope
	}
}

// SumarMontos es una funcion variadica (Unidad 1: Funciones) que suma montos arbitrarios.
func SumarMontos(montos ...float64) float64 {
	var total float64
	for _, m := range montos {
		total += m
	}
	return total
}

// FormatearUSD formatea un valor monetario en dolares estadounidenses.
func FormatearUSD(monto float64) string {
	return fmt.Sprintf("$%.2f", monto)
}
