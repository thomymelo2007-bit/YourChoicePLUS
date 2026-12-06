package planes

import (
	"errors"
	"fmt"
	"strings"

	"YourChoicePLUS/catalogo"
	"YourChoicePLUS/utilidades"
)

// CalculadorPlan es la interfaz que define el comportamiento obligatorio
// de cualquier plan dentro del sistema YourChoice PLUS.
type CalculadorPlan interface {
	CalcularTotal() (float64, error)
	MostrarResumen() string
}

// PlanPersonalizado implementa la interfaz CalculadorPlan.
// Sus campos estan encapsulados para proteger las reglas de negocio.
type PlanPersonalizado struct {
	usuario      string
	series       []*catalogo.Serie // Slice para almacenar el orden de las series elegidas
	idsAgregados map[int]bool      // Map para verificar duplicados de forma rapida
	limiteSeries int
	precioMaximo float64
}

// NuevoPlan crea un plan personalizado validando que exista un nombre de usuario.
func NuevoPlan(usuario string) (*PlanPersonalizado, error) {
	if strings.TrimSpace(usuario) == "" {
		return nil, errors.New("el nombre de usuario no puede estar vacio")
	}

	return &PlanPersonalizado{
		usuario:      usuario,
		series:       make([]*catalogo.Serie, 0),
		idsAgregados: make(map[int]bool),
		limiteSeries: 30,
		precioMaximo: 200.0,
	}, nil
}

// AgregarSerie anade una serie al plan verificando limites y evitando duplicados.
func (p *PlanPersonalizado) AgregarSerie(s *catalogo.Serie) error {
	if s == nil {
		return errors.New("la serie seleccionada no es valida")
	}
	if len(p.series) >= p.limiteSeries {
		return fmt.Errorf("has alcanzado el limite maximo de %d series", p.limiteSeries)
	}
	if p.idsAgregados[s.ObtenerID()] {
		return errors.New("esta serie ya esta agregada en tu plan")
	}

	p.series = append(p.series, s)
	p.idsAgregados[s.ObtenerID()] = true
	return nil
}

// EliminarSerie quita una serie del plan segun su ID y actualiza el map de control.
func (p *PlanPersonalizado) EliminarSerie(id int) error {
	if !p.idsAgregados[id] {
		return errors.New("esa serie no se encuentra en tu plan actual")
	}

	// Reconstruimos el slice sin la serie eliminada
	for i, s := range p.series {
		if s.ObtenerID() == id {
			p.series = append(p.series[:i], p.series[i+1:]...)
			delete(p.idsAgregados, id)
			return nil
		}
	}
	return errors.New("no se pudo eliminar la serie")
}

// CalcularTotal suma el precio de cada serie segun su popularidad.
// Si supera el limite de $200, el sistema ajusta el costo al maximo permitido.
func (p *PlanPersonalizado) CalcularTotal() (float64, error) {
	if len(p.series) == 0 {
		return 0, errors.New("el plan no tiene series seleccionadas todavia")
	}

	var total float64
	for _, s := range p.series {
		precio, err := utilidades.ObtenerPrecio(s.ObtenerPopularidad())
		if err != nil {
			return 0, err
		}
		total += precio
	}

	if total > p.precioMaximo {
		total = p.precioMaximo
	}
	return total, nil
}

// MostrarResumen genera el detalle completo del plan y su costo final.
func (p *PlanPersonalizado) MostrarResumen() string {
	var salida strings.Builder
	salida.WriteString(fmt.Sprintf("\n===== PLAN DE %s =====\n", strings.ToUpper(p.usuario)))

	if len(p.series) == 0 {
		salida.WriteString("Aun no has agregado series a tu plan.\n")
		return salida.String()
	}

	for _, s := range p.series {
		precio, _ := utilidades.ObtenerPrecio(s.ObtenerPopularidad())
		salida.WriteString(fmt.Sprintf("- [ID %d] %s (%s) -> $%.2f\n",
			s.ObtenerID(), s.ObtenerNombre(), s.ObtenerPopularidad(), precio))
	}

	total, err := p.CalcularTotal()
	if err != nil {
		salida.WriteString(fmt.Sprintf("Error al calcular: %v\n", err))
	} else {
		salida.WriteString(fmt.Sprintf("Total de series: %d / %d\n", len(p.series), p.limiteSeries))
		salida.WriteString(fmt.Sprintf("Costo mensual estimado: $%.2f (Tope maximo: $%.2f)\n", total, p.precioMaximo))
	}

	return salida.String()
}
