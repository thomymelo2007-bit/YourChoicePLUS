package concurrencia

import (
    "fmt"
    "sync"
    "sync/atomic"
    "time"
)

// EventoAuditoria representa un evento procesado de forma asincrona por el sistema.
type EventoAuditoria struct {
    Secuencia int64     `json:"secuencia"`
    Accion    string    `json:"accion"`
    Detalle   string    `json:"detalle"`
    FechaHora time.Time `json:"fecha_hora"`
}

// MonitorAuditoria implementa concurrencia en Go (Unidad 4: Goroutines y Canales).
type MonitorAuditoria struct {
    canalEventos chan EventoAuditoria
    mu           sync.RWMutex
    historial    []EventoAuditoria
    contador     atomic.Int64
    wg           sync.WaitGroup
    cerrado      atomic.Bool
}

// NuevoMonitorAuditoria crea el monitor y arranca su goroutine consumidora.
func NuevoMonitorAuditoria(capacidadBuffer int) *MonitorAuditoria {
    if capacidadBuffer <= 0 {
        capacidadBuffer = 64
    }
    m := &MonitorAuditoria{
        canalEventos: make(chan EventoAuditoria, capacidadBuffer),
        historial:    make([]EventoAuditoria, 0, capacidadBuffer),
    }
    m.wg.Add(1)
    go m.procesarEventos(m.canalEventos)
    return m
}

func (m *MonitorAuditoria) procesarEventos(entrada <-chan EventoAuditoria) {
    defer m.wg.Done()
    for ev := range entrada {
        m.mu.Lock()
        m.historial = append(m.historial, ev)
        m.mu.Unlock()
    }
}

// Registrar envia un evento al canal sin bloquear si el buffer tiene espacio.
func (m *MonitorAuditoria) Registrar(accion, detalle string) {
    if m.cerrado.Load() {
        return
    }
    seq := m.contador.Add(1)
    ev := EventoAuditoria{
        Secuencia: seq,
        Accion:    accion,
        Detalle:   detalle,
        FechaHora: time.Now().UTC(),
    }
    select {
    case m.canalEventos <- ev:
    default:
        m.mu.Lock()
        m.historial = append(m.historial, ev)
        m.mu.Unlock()
    }
}

// ObtenerHistorial retorna una copia segura del historial de eventos registrados.
func (m *MonitorAuditoria) ObtenerHistorial() []EventoAuditoria {
    m.mu.RLock()
    defer m.mu.RUnlock()

    copia := make([]EventoAuditoria, len(m.historial))
    copy(copia, m.historial)
    return copia
}

// TotalEventos retorna el numero total de eventos emitidos usando operacion atomica.
func (m *MonitorAuditoria) TotalEventos() int64 {
    return m.contador.Load()
}

// Cerrar detiene el canal de eventos y espera a que la goroutine finalice limpiamente.
func (m *MonitorAuditoria) Cerrar() {
    if m.cerrado.CompareAndSwap(false, true) {
        close(m.canalEventos)
        m.wg.Wait()
    }
}

// ProcesarNotificacionesConcurrentes demuestra fan-out/fan-in con goroutines,
// WaitGroup y canal unidireccional de salida (chan<-).
func ProcesarNotificacionesConcurrentes(usuarios []string, mensaje string) []string {
    resultados := make(chan string, len(usuarios))
    var wg sync.WaitGroup

    for _, usuario := range usuarios {
        wg.Add(1)
        go func(u string, salida chan<- string) {
            defer wg.Done()
            salida <- fmt.Sprintf("Notificacion enviada a %s: %s", u, mensaje)
        }(usuario, resultados)
    }

    wg.Wait()
    close(resultados)

    confirmaciones := make([]string, 0, len(usuarios))
    for msg := range resultados {
        confirmaciones = append(confirmaciones, msg)
    }
    return confirmaciones
}