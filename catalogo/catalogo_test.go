package catalogo

import "testing"

func TestNuevaSerieYGettersSetters(t *testing.T) {
    s, err := NuevaSerie(1, "Breaking Bad", "Drama", "Alta")
    if err != nil {
        t.Fatalf("no se esperaba error al crear serie valida: %v", err)
    }

    if s.ID() != 1 || s.Nombre() != "Breaking Bad" || s.Genero() != "Drama" || s.Popularidad() != "Alta" {
        t.Fatalf("getters no devolvieron los valores esperados")
    }

    if err := s.SetPopularidad("Media"); err != nil {
        t.Fatalf("no se esperaba error al actualizar popularidad a Media: %v", err)
    }
    if s.Popularidad() != "Media" {
        t.Fatalf("se esperaba popularidad Media, se obtuvo %s", s.Popularidad())
    }

    if err := s.SetPopularidad("Extrema"); err == nil {
        t.Fatalf("se esperaba error con popularidad invalida")
    }
}

func TestCatalogoCRUD(t *testing.T) {
    cat := NuevoCatalogo()
    if cat.TotalSeries() != 10 {
        t.Fatalf("se esperaban 10 series base, se obtuvieron %d", cat.TotalSeries())
    }

    creada, err := cat.AgregarSerie("Severance", "Ciencia Ficcion", "Alta")
    if err != nil {
        t.Fatalf("error al agregar serie: %v", err)
    }
    if creada.ID() != 11 {
        t.Fatalf("se esperaba ID 11, se obtuvo %d", creada.ID())
    }

    if _, err := cat.ActualizarSerie(11, "Severance", "Suspenso", "Media"); err != nil {
        t.Fatalf("error al actualizar serie: %v", err)
    }

    if err := cat.EliminarSerie(11); err != nil {
        t.Fatalf("error al eliminar serie: %v", err)
    }
    if cat.TotalSeries() != 10 {
        t.Fatalf("se esperaban 10 series tras eliminar, se obtuvieron %d", cat.TotalSeries())
    }
}