package planes

import (
    "errors"
    "fmt"
    "strings"

    "YourChoicePLUS/catalogo"
    "YourChoicePLUS/utilidades"
)

const (
    LimiteSeriesPorDefecto = 30
    PrecioMaximoPorDefecto = 200.0
    DescuentoFamiliarPct   = 15.0
)

// PlanJSON es el DTO serializable a JSON para cualquier tipo que implemente CalculadorPlan.
type PlanJSON struct {
    ID           int                  `json:"id"`
    Tipo         string               `json:"tipo"`
    Usuario      string               `json:"usuario"`
    Perfiles     int                  `json:"perfiles"`
    DescuentoPct float64              `json:"descuento_pct"`
    Series       []catalogo.SerieJSON `json:"series"`
    TotalSeries  int                  `json:"total_series"`
    LimiteSeries int                  `json:"limite_series"`
    PrecioMaximo float64              `json:"precio_maximo_usd"`
    CostoMensual float64              `json:"costo_mensual_usd"`
    Resumen      string               `json:"resumen"`
}

// CalculadorPlan es la interfaz que define el comportamiento obligatorio
// de cualquier plan dentro del sistema YourChoice PLUS (Unidad 3: Interfaces y Polimorfismo).
type CalculadorPlan interface {
    Tipo() string
    Usuario() string
    AgregarSerie(s *catalogo.Serie) error
    EliminarSerie(id int) error
    CalcularTotal() (float64, error)
    MostrarResumen() string
    AJSON(id int) PlanJSON
}

// PlanPersonalizado implementa la interfaz CalculadorPlan.
type PlanPersonalizado struct {
    usuario      string
    series       []*catalogo.Serie
    idsAgregados map[int]bool
    limiteSeries int
    precioMaximo float64
}

// NuevoPlan crea un plan personalizado validando que exista un nombre de usuario.
func NuevoPlan(usuario string) (*PlanPersonalizado, error) {
    if strings.TrimSpace(usuario) == "" {
        return nil, errors.New("el nombre de usuario no puede estar vacio")
    }

    return &PlanPersonalizado{
        usuario:      strings.TrimSpace(usuario),
        series:       make([]*catalogo.Serie, 0),
        idsAgregados: make(map[int]bool),
        limiteSeries: LimiteSeriesPorDefecto,
        precioMaximo: PrecioMaximoPorDefecto,
    }, nil
}

func (p *PlanPersonalizado) Tipo() string    { return "personalizado" }
func (p *PlanPersonalizado) Usuario() string { return p.usuario }

func (p *PlanPersonalizado) Series() []*catalogo.Serie {
    copia := make([]*catalogo.Serie, len(p.series))
    copy(copia, p.series)
    return copia
}

func (p *PlanPersonalizado) AgregarSerie(s *catalogo.Serie) error {
    if s == nil {
        return errors.New("la serie seleccionada no es valida")
    }
    if len(p.series) >= p.limiteSeries {
        return fmt.Errorf("has alcanzado el limite maximo de %d series", p.limiteSeries)
    }
    if p.idsAgregados[s.ID()] {
        return errors.New("esta serie ya esta agregada en tu plan")
    }

    p.series = append(p.series, s)
    p.idsAgregados[s.ID()] = true
    return nil
}

func (p *PlanPersonalizado) EliminarSerie(id int) error {
    if !p.idsAgregados[id] {
        return errors.New("esa serie no se encuentra en tu plan actual")
    }

    for i, s := range p.series {
        if s.ID() == id {
            p.series = append(p.series[:i], p.series[i+1:]...)
            delete(p.idsAgregados, id)
            return nil
        }
    }
    return errors.New("no se pudo eliminar la serie")
}

func (p *PlanPersonalizado) CalcularTotal() (float64, error) {
    if len(p.series) == 0 {
        return 0, errors.New("el plan no tiene series seleccionadas todavia")
    }

    var total float64
    for _, s := range p.series {
        precio, err := utilidades.ObtenerPrecio(s.Popularidad())
        if err != nil {
            return 0, err
        }
        total += precio
    }

    utilidades.AplicarTopePorReferencia(&total, p.precioMaximo)
    return total, nil
}

func (p *PlanPersonalizado) MostrarResumen() string {
    var salida strings.Builder
    salida.WriteString(fmt.Sprintf("\n===== PLAN PERSONALIZADO DE %s =====\n", strings.ToUpper(p.usuario)))

    if len(p.series) == 0 {
        salida.WriteString("Aun no has agregado series a tu plan.\n")
        return salida.String()
    }

    for _, s := range p.series {
        precio, _ := utilidades.ObtenerPrecio(s.Popularidad())
        salida.WriteString(fmt.Sprintf("- [ID %d] %s (%s) -> %s\n",
            s.ID(), s.Nombre(), s.Popularidad(), utilidades.FormatearUSD(precio)))
    }

    total, err := p.CalcularTotal()
    if err != nil {
        salida.WriteString(fmt.Sprintf("Error al calcular: %v\n", err))
    } else {
        salida.WriteString(fmt.Sprintf("Total de series: %d / %d\n", len(p.series), p.limiteSeries))
        salida.WriteString(fmt.Sprintf("Costo mensual estimado: %s (Tope maximo: %s)\n",
            utilidades.FormatearUSD(total), utilidades.FormatearUSD(p.precioMaximo)))
    }

    return salida.String()
}

func (p *PlanPersonalizado) AJSON(id int) PlanJSON {
    seriesJSON := make([]catalogo.SerieJSON, 0, len(p.series))
    for _, s := range p.series {
        seriesJSON = append(seriesJSON, s.AJSON())
    }
    total, err := p.CalcularTotal()
    if err != nil {
        total = 0
    }
    return PlanJSON{
        ID:           id,
        Tipo:         p.Tipo(),
        Usuario:      p.usuario,
        Perfiles:     1,
        DescuentoPct: 0,
        Series:       seriesJSON,
        TotalSeries:  len(p.series),
        LimiteSeries: p.limiteSeries,
        PrecioMaximo: p.precioMaximo,
        CostoMensual: total,
        Resumen:      p.MostrarResumen(),
    }
}

// PlanFamiliar es el segundo tipo concreto que implementa CalculadorPlan.
type PlanFamiliar struct {
    *PlanPersonalizado
    perfiles     int
    descuentoPct float64
}

func NuevoPlanFamiliar(usuario string, perfiles int) (*PlanFamiliar, error) {
    if perfiles < 2 || perfiles > 5 {
        return nil, errors.New("el plan familiar requiere entre 2 y 5 perfiles")
    }
    base, err := NuevoPlan(usuario)
    if err != nil {
        return nil, err
    }
    return &PlanFamiliar{
        PlanPersonalizado: base,
        perfiles:          perfiles,
        descuentoPct:      DescuentoFamiliarPct,
    }, nil
}

func (pf *PlanFamiliar) Tipo() string  { return "familiar" }
func (pf *PlanFamiliar) Perfiles() int { return pf.perfiles }

func (pf *PlanFamiliar) SetPerfiles(perfiles int) error {
    if perfiles < 2 || perfiles > 5 {
        return errors.New("el plan familiar requiere entre 2 y 5 perfiles")
    }
    pf.perfiles = perfiles
    return nil
}

func (pf *PlanFamiliar) CalcularTotal() (float64, error) {
    if len(pf.series) == 0 {
        return 0, errors.New("el plan familiar no tiene series seleccionadas todavia")
    }

    var subtotal float64
    for _, s := range pf.series {
        precio, err := utilidades.ObtenerPrecio(s.Popularidad())
        if err != nil {
            return 0, err
        }
        subtotal += precio
    }

    aplicarDescuento := utilidades.GeneradorDescuento(pf.descuentoPct)
    total := aplicarDescuento(subtotal)
    utilidades.AplicarTopePorReferencia(&total, pf.precioMaximo)
    return total, nil
}

func (pf *PlanFamiliar) MostrarResumen() string {
    var salida strings.Builder
    salida.WriteString(fmt.Sprintf("\n===== PLAN FAMILIAR DE %s (%d PERFILES) =====\n",
        strings.ToUpper(pf.usuario), pf.perfiles))

    if len(pf.series) == 0 {
        salida.WriteString("Aun no has agregado series al plan familiar.\n")
        return salida.String()
    }

    for _, s := range pf.series {
        precio, _ := utilidades.ObtenerPrecio(s.Popularidad())
        salida.WriteString(fmt.Sprintf("- [ID %d] %s (%s) -> %s\n",
            s.ID(), s.Nombre(), s.Popularidad(), utilidades.FormatearUSD(precio)))
    }

    total, err := pf.CalcularTotal()
    if err != nil {
        salida.WriteString(fmt.Sprintf("Error al calcular: %v\n", err))
    } else {
        salida.WriteString(fmt.Sprintf("Total de series: %d / %d | Descuento familiar: %.0f%%\n",
            len(pf.series), pf.limiteSeries, pf.descuentoPct))
        salida.WriteString(fmt.Sprintf("Costo mensual estimado: %s (Tope maximo: %s)\n",
            utilidades.FormatearUSD(total), utilidades.FormatearUSD(pf.precioMaximo)))
    }

    return salida.String()
}

func (pf *PlanFamiliar) AJSON(id int) PlanJSON {
    dto := pf.PlanPersonalizado.AJSON(id)
    total, err := pf.CalcularTotal()
    if err != nil {
        total = 0
    }
    dto.Tipo = pf.Tipo()
    dto.Perfiles = pf.perfiles
    dto.DescuentoPct = pf.descuentoPct
    dto.CostoMensual = total
    dto.Resumen = pf.MostrarResumen()
    return dto
}

func CalcularIngresoTotal(planesLista []CalculadorPlan) float64 {
    var montos []float64
    for _, p := range planesLista {
        if total, err := p.CalcularTotal(); err == nil {
            montos = append(montos, total)
        }
    }
    return utilidades.SumarMontos(montos...)
}

func InspeccionarPlan(p CalculadorPlan) string {
    switch concreto := p.(type) {
    case *PlanFamiliar:
        return fmt.Sprintf("PlanFamiliar de %s con %d perfiles (%.0f%% dto.)",
            concreto.Usuario(), concreto.Perfiles(), concreto.descuentoPct)
    case *PlanPersonalizado:
        return fmt.Sprintf("PlanPersonalizado individual de %s", concreto.Usuario())
    default:
        return "Tipo de plan no reconocido"
    }
}