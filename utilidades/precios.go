package utilidades

import "errors"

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
