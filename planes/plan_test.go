package planes

import (
	"testing"

	"YourChoicePLUS/catalogo"
)

func TestPlanPersonalizadoYTopeMaximo(t *testing.T) {
	plan, err := NuevoPlan("Thomas")
	if err != nil {
		t.Fatalf("no se esperaba error creando plan: %v", err)
	}

	// Agregamos 20 series de popularidad Alta ($12 c/u = $240) para verificar el tope de $200.
	for i := 1; i <= 20; i++ {
		s, err := catalogo.NuevaSerie(i, "Serie "+string(rune('A'+i)), "Drama", "Alta")
		if err != nil {
			t.Fatalf("error creando serie: %v", err)
		}
		if err := plan.AgregarSerie(s); err != nil {
			t.Fatalf("error agregando serie %d: %v", i, err)
		}
	}

	total, err := plan.CalcularTotal()
	if err != nil {
		t.Fatalf("error calculando total: %v", err)
	}
	if total != 200.0 {
		t.Fatalf("se esperaba tope de 200.0, se obtuvo %.2f", total)
	}
}

func TestPolimorfismoPlanPersonalizadoYFamiliar(t *testing.T) {
	s1, _ := catalogo.NuevaSerie(1, "Breaking Bad", "Drama", "Alta")    // $12
	s2, _ := catalogo.NuevaSerie(2, "The Witcher", "Fantasia", "Media") // $8

	personal, err := NuevoPlan("Thomas")
	if err != nil {
		t.Fatalf("error creando plan personalizado: %v", err)
	}
	_ = personal.AgregarSerie(s1)
	_ = personal.AgregarSerie(s2) // $20.00

	familiar, err := NuevoPlanFamiliar("Familia Melo", 4)
	if err != nil {
		t.Fatalf("error creando plan familiar: %v", err)
	}
	_ = familiar.AgregarSerie(s1)
	_ = familiar.AgregarSerie(s2) // $20.00 - 15% = $17.00

	totalPersonal, _ := personal.CalcularTotal()
	totalFamiliar, _ := familiar.CalcularTotal()

	if totalPersonal != 20.0 {
		t.Fatalf("se esperaba 20.00 en plan personalizado, se obtuvo %.2f", totalPersonal)
	}
	if totalFamiliar != 17.0 {
		t.Fatalf("se esperaba 17.00 en plan familiar (15%% dto), se obtuvo %.2f", totalFamiliar)
	}

	ingreso := CalcularIngresoTotal([]CalculadorPlan{personal, familiar})
	if ingreso != 37.0 {
		t.Fatalf("se esperaba ingreso total polimorfico de 37.00, se obtuvo %.2f", ingreso)
	}
}
