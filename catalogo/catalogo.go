package catalogo

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"YourChoicePLUS/utilidades"
)

// Serie representa una serie disponible en la plataforma.
// Sus atributos son privados (minuscula) para aplicar encapsulacion (Unidad 3).
type Serie struct {
	id          int
	nombre      string
	genero      string
	popularidad string
}

// SerieJSON es el DTO empleado para serializacion JSON en los Servicios Web (Unidad 4).
type SerieJSON struct {
	ID          int     `json:"id"`
	Nombre      string  `json:"nombre"`
	Genero      string  `json:"genero"`
	Popularidad string  `json:"popularidad"`
	PrecioUSD   float64 `json:"precio_usd"`
}

// NuevaSerie es el constructor que valida los datos antes de crear una Serie (Unidad 2 y 3).
func NuevaSerie(id int, nombre, genero, popularidad string) (*Serie, error) {
	if id <= 0 {
		return nil, errors.New("el ID de la serie debe ser mayor que cero")
	}
	if strings.TrimSpace(nombre) == "" {
		return nil, errors.New("el nombre de la serie no puede estar vacio")
	}
	if strings.TrimSpace(genero) == "" {
		return nil, errors.New("el genero de la serie no puede estar vacio")
	}
	if !utilidades.EsPopularidadValida(popularidad) {
		return nil, errors.New("popularidad invalida para la serie: debe ser Alta, Media o Baja")
	}

	return &Serie{
		id:          id,
		nombre:      strings.TrimSpace(nombre),
		genero:      strings.TrimSpace(genero),
		popularidad: popularidad,
	}, nil
}

// Getters idiomaticos de Go (sin prefijo Obtener, segun buenas practicas del lenguaje).
func (s *Serie) ID() int             { return s.id }
func (s *Serie) Nombre() string      { return s.nombre }
func (s *Serie) Genero() string      { return s.genero }
func (s *Serie) Popularidad() string { return s.popularidad }

// Setters encapsulados con validacion (Unidad 3: Encapsulacion y Manejo de Errores).
func (s *Serie) SetNombre(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("el nombre de la serie no puede estar vacio")
	}
	s.nombre = strings.TrimSpace(nombre)
	return nil
}

func (s *Serie) SetGenero(genero string) error {
	if strings.TrimSpace(genero) == "" {
		return errors.New("el genero de la serie no puede estar vacio")
	}
	s.genero = strings.TrimSpace(genero)
	return nil
}

func (s *Serie) SetPopularidad(popularidad string) error {
	if !utilidades.EsPopularidadValida(popularidad) {
		return errors.New("popularidad invalida: debe ser Alta, Media o Baja")
	}
	s.popularidad = popularidad
	return nil
}

// Precio retorna el costo mensual individual de la serie segun su popularidad.
func (s *Serie) Precio() (float64, error) {
	return utilidades.ObtenerPrecio(s.popularidad)
}

// AJSON convierte la entidad encapsulada Serie a su estructura serializable.
func (s *Serie) AJSON() SerieJSON {
	precio, _ := utilidades.ObtenerPrecio(s.popularidad)
	return SerieJSON{
		ID:          s.id,
		Nombre:      s.nombre,
		Genero:      s.genero,
		Popularidad: s.popularidad,
		PrecioUSD:   precio,
	}
}

// MarshalJSON implementa json.Marshaler para serializar Serie directamente a JSON.
func (s *Serie) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.AJSON())
}

// MostrarInfo devuelve una linea legible para consola.
func (s *Serie) MostrarInfo() string {
	precio, _ := utilidades.ObtenerPrecio(s.popularidad)
	return fmt.Sprintf("%d. %s | Genero: %s | Popularidad: %s | Precio: %s",
		s.id, s.nombre, s.genero, s.popularidad, utilidades.FormatearUSD(precio))
}

// Catalogo administra la lista de series disponibles usando un slice (Unidad 2)
// y proteccion concurrente mediante sync.RWMutex (Unidad 4).
type Catalogo struct {
	mu          sync.RWMutex
	series      []*Serie
	siguienteID int
}

// NuevoCatalogo carga las 10 series base originales del sistema YourChoice PLUS.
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

	lista := make([]*Serie, 0, len(datosBase))
	for i, d := range datosBase {
		serie, err := NuevaSerie(i+1, d.nombre, d.genero, d.popularidad)
		if err == nil {
			lista = append(lista, serie)
		}
	}

	return &Catalogo{
		series:      lista,
		siguienteID: len(lista) + 1,
	}
}

// MostrarCatalogo imprime todas las series disponibles en consola.
func (c *Catalogo) MostrarCatalogo() {
	c.mu.RLock()
	defer c.mu.RUnlock()

	fmt.Println("\n===== CATALOGO DE SERIES =====")
	for _, serie := range c.series {
		fmt.Println(serie.MostrarInfo())
	}
}

// ListarSeries retorna una copia del slice de series, opcionalmente filtrado por popularidad o genero.
func (c *Catalogo) ListarSeries(popularidad, genero string) []*Serie {
	c.mu.RLock()
	defer c.mu.RUnlock()

	popFiltro := strings.TrimSpace(popularidad)
	genFiltro := strings.ToLower(strings.TrimSpace(genero))

	resultado := make([]*Serie, 0, len(c.series))
	for _, serie := range c.series {
		if popFiltro != "" && !strings.EqualFold(serie.Popularidad(), popFiltro) {
			continue
		}
		if genFiltro != "" && !strings.Contains(strings.ToLower(serie.Genero()), genFiltro) {
			continue
		}
		resultado = append(resultado, serie)
	}
	return resultado
}

// ObtenerSeriePorID busca una serie por su numero de ID y devuelve error si no existe.
func (c *Catalogo) ObtenerSeriePorID(id int) (*Serie, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, serie := range c.series {
		if serie.ID() == id {
			return serie, nil
		}
	}
	return nil, errors.New("no se encontro ninguna serie con ese ID")
}

// AgregarSerie crea y agrega una nueva serie al catalogo asignando un ID incremental.
func (c *Catalogo) AgregarSerie(nombre, genero, popularidad string) (*Serie, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, existente := range c.series {
		if strings.EqualFold(existente.Nombre(), strings.TrimSpace(nombre)) {
			return nil, errors.New("ya existe una serie con ese nombre en el catalogo")
		}
	}

	nueva, err := NuevaSerie(c.siguienteID, nombre, genero, popularidad)
	if err != nil {
		return nil, err
	}

	c.series = append(c.series, nueva)
	c.siguienteID++
	return nueva, nil
}

// ActualizarSerie modifica los datos de una serie existente aplicando los setters validados.
func (c *Catalogo) ActualizarSerie(id int, nombre, genero, popularidad string) (*Serie, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, serie := range c.series {
		if serie.ID() == id {
			if strings.TrimSpace(nombre) != "" {
				if err := serie.SetNombre(nombre); err != nil {
					return nil, err
				}
			}
			if strings.TrimSpace(genero) != "" {
				if err := serie.SetGenero(genero); err != nil {
					return nil, err
				}
			}
			if strings.TrimSpace(popularidad) != "" {
				if err := serie.SetPopularidad(popularidad); err != nil {
					return nil, err
				}
			}
			return serie, nil
		}
	}
	return nil, errors.New("no se encontro ninguna serie con ese ID")
}

// EliminarSerie quita una serie del catalogo por su ID.
func (c *Catalogo) EliminarSerie(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, serie := range c.series {
		if serie.ID() == id {
			c.series = append(c.series[:i], c.series[i+1:]...)
			return nil
		}
	}
	return errors.New("no se encontro ninguna serie con ese ID")
}

// TotalSeries devuelve la cantidad actual de series registradas en el catalogo.
func (c *Catalogo) TotalSeries() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.series)
}
