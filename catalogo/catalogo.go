package catalogo

import (
	"errors"
	"fmt"
)

// Serie representa una serie disponible en la plataforma.
// Sus atributos son privados (minuscula) para aplicar encapsulacion.
type Serie struct {
	id          int
	nombre      string
	genero      string
	popularidad string
}

// NuevaSerie es el constructor que valida los datos antes de crear una Serie.
func NuevaSerie(id int, nombre, genero, popularidad string) (*Serie, error) {
	if nombre == "" {
		return nil, errors.New("el nombre de la serie no puede estar vacio")
	}
	if popularidad != "Alta" && popularidad != "Media" && popularidad != "Baja" {
		return nil, errors.New("popularidad invalida para la serie")
	}

	return &Serie{
		id:          id,
		nombre:      nombre,
		genero:      genero,
		popularidad: popularidad,
	}, nil
}

// Metodos Getters para acceder de forma controlada a los atributos privados
func (s *Serie) ObtenerID() int             { return s.id }
func (s *Serie) ObtenerNombre() string      { return s.nombre }
func (s *Serie) ObtenerGenero() string      { return s.genero }
func (s *Serie) ObtenerPopularidad() string { return s.popularidad }

func (s *Serie) MostrarInfo() string {
	return fmt.Sprintf("%d. %s | Genero: %s | Popularidad: %s", s.id, s.nombre, s.genero, s.popularidad)
}

// Catalogo administra la lista de series disponibles usando un slice (estructura de datos).
type Catalogo struct {
	series []*Serie
}

// NuevoCatalogo carga las series base del sistema YourChoice PLUS.
func NuevoCatalogo() *Catalogo {
	datosBase := []struct {
		nombre      string
		genero      string
		popularidad string
	}{
		{"Breaking Bad", "Drama", "Alta"},
		{"Dark", "Ciencia Ficcion", "Alta"},
		{"The Witcher", "Fantasia", "Media"},
		{"Wednesday", "Misterio", "Alta"},
		{"Stranger Things", "Ciencia Ficcion", "Alta"},
		{"The Boys", "Accion", "Alta"},
		{"Loki", "Superheroes", "Media"},
		{"Money Heist", "Suspenso", "Alta"},
		{"Peaky Blinders", "Drama", "Media"},
		{"The Walking Dead", "Terror", "Baja"},
	}

	var lista []*Serie
	for i, d := range datosBase {
		serie, err := NuevaSerie(i+1, d.nombre, d.genero, d.popularidad)
		if err == nil {
			lista = append(lista, serie)
		}
	}

	return &Catalogo{series: lista}
}

// MostrarCatalogo imprime todas las series disponibles en consola.
func (c *Catalogo) MostrarCatalogo() {
	fmt.Println("\n===== CATALOGO DE SERIES =====")
	for _, serie := range c.series {
		fmt.Println(serie.MostrarInfo())
	}
}

// ObtenerSeriePorID busca una serie por su numero de ID y devuelve error si no existe.
func (c *Catalogo) ObtenerSeriePorID(id int) (*Serie, error) {
	for _, serie := range c.series {
		if serie.ObtenerID() == id {
			return serie, nil
		}
	}
	return nil, errors.New("no se encontro ninguna serie con ese ID")
}
