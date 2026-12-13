package api

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"YourChoicePLUS/catalogo"
	"YourChoicePLUS/concurrencia"
	"YourChoicePLUS/planes"
)

// Servidor expone los Servicios Web RESTful JSON de YourChoice PLUS (Unidad 4).
type Servidor struct {
	catalogo       *catalogo.Catalogo
	auditoria      *concurrencia.MonitorAuditoria
	muPlanes       sync.RWMutex
	planesActivos  map[int]planes.CalculadorPlan
	siguienteIDPln int
	mux            *http.ServeMux
}

// NuevoServidor inicializa el servidor con el catalogo base, planes de ejemplo y rutas HTTP.
func NuevoServidor(cat *catalogo.Catalogo, aud *concurrencia.MonitorAuditoria) *Servidor {
	s := &Servidor{
		catalogo:       cat,
		auditoria:      aud,
		planesActivos:  make(map[int]planes.CalculadorPlan),
		siguienteIDPln: 1,
		mux:            http.NewServeMux(),
	}

	// Precargamos 2 planes (uno Personalizado y uno Familiar) para demostrar polimorfismo en GET /api/planes.
	s.cargarPlanesDemostracion()
	s.registrarRutas()
	return s
}

func (s *Servidor) cargarPlanesDemostracion() {
	if p1, err := planes.NuevoPlan("Thomas Melo"); err == nil {
		if s1, err := s.catalogo.ObtenerSeriePorID(1); err == nil {
			_ = p1.AgregarSerie(s1)
		}
		if s2, err := s.catalogo.ObtenerSeriePorID(2); err == nil {
			_ = p1.AgregarSerie(s2)
		}
		s.planesActivos[s.siguienteIDPln] = p1
		s.siguienteIDPln++
	}

	if p2, err := planes.NuevoPlanFamiliar("Familia Melo", 4); err == nil {
		if s3, err := s.catalogo.ObtenerSeriePorID(3); err == nil {
			_ = p2.AgregarSerie(s3)
		}
		if s5, err := s.catalogo.ObtenerSeriePorID(5); err == nil {
			_ = p2.AgregarSerie(s5)
		}
		if s10, err := s.catalogo.ObtenerSeriePorID(10); err == nil {
			_ = p2.AgregarSerie(s10)
		}
		s.planesActivos[s.siguienteIDPln] = p2
		s.siguienteIDPln++
	}
}

func (s *Servidor) registrarRutas() {
	// 13 Servicios Web RESTful compatibles con Go 1.21
	s.mux.HandleFunc("/api/salud", s.manejarSalud)
	s.mux.HandleFunc("/api/series", s.manejarSeriesColeccion)
	s.mux.HandleFunc("/api/series/", s.manejarSeriePorID)
	s.mux.HandleFunc("/api/planes", s.manejarPlanesColeccion)
	s.mux.HandleFunc("/api/planes/", s.manejarPlanPorID)
	s.mux.HandleFunc("/api/auditoria", s.manejarAuditoria)
}

// Handler retorna el http.Handler principal con cabeceras CORS y JSON.
func (s *Servidor) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

func escribirJSON(w http.ResponseWriter, codigo int, datos interface{}) {
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(datos)
}

func escribirError(w http.ResponseWriter, codigo int, mensaje string) {
	escribirJSON(w, codigo, map[string]string{"error": mensaje})
}

// 1. GET /api/salud
func (s *Servidor) manejarSalud(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
		return
	}

	s.muPlanes.RLock()
	totalPlanes := len(s.planesActivos)
	s.muPlanes.RUnlock()

	escribirJSON(w, http.StatusOK, map[string]interface{}{
		"estado":            "activo",
		"servicio":          "YourChoice PLUS API",
		"version":           "1.0.0",
		"total_series":      s.catalogo.TotalSeries(),
		"total_planes":      totalPlanes,
		"eventos_auditados": s.auditoria.TotalEventos(),
		"timestamp":         time.Now().UTC().Format(time.RFC3339),
	})
}

// 2. GET /api/series  |  3. POST /api/series
func (s *Servidor) manejarSeriesColeccion(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		pop := r.URL.Query().Get("popularidad")
		gen := r.URL.Query().Get("genero")
		lista := s.catalogo.ListarSeries(pop, gen)

		respuesta := make([]catalogo.SerieJSON, 0, len(lista))
		for _, item := range lista {
			respuesta = append(respuesta, item.AJSON())
		}
		s.auditoria.Registrar("LISTAR_SERIES", "Consulta al catalogo de series")
		escribirJSON(w, http.StatusOK, map[string]interface{}{
			"total":  len(respuesta),
			"series": respuesta,
		})

	case http.MethodPost:
		var req struct {
			Nombre      string `json:"nombre"`
			Genero      string `json:"genero"`
			Popularidad string `json:"popularidad"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			escribirError(w, http.StatusBadRequest, "cuerpo JSON invalido")
			return
		}

		creada, err := s.catalogo.AgregarSerie(req.Nombre, req.Genero, req.Popularidad)
		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}

		s.auditoria.Registrar("CREAR_SERIE", "Serie creada: "+creada.Nombre())
		escribirJSON(w, http.StatusCreated, creada.AJSON())

	default:
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
	}
}

// 4. GET /api/series/{id}  |  5. PUT /api/series/{id}  |  6. DELETE /api/series/{id}
func (s *Servidor) manejarSeriePorID(w http.ResponseWriter, r *http.Request) {
	idTexto := strings.TrimPrefix(r.URL.Path, "/api/series/")
	idTexto = strings.Trim(idTexto, "/")
	id, err := strconv.Atoi(idTexto)
	if err != nil || id <= 0 {
		escribirError(w, http.StatusBadRequest, "ID de serie invalido")
		return
	}

	switch r.Method {
	case http.MethodGet:
		serie, err := s.catalogo.ObtenerSeriePorID(id)
		if err != nil {
			escribirError(w, http.StatusNotFound, err.Error())
			return
		}
		escribirJSON(w, http.StatusOK, serie.AJSON())

	case http.MethodPut:
		var req struct {
			Nombre      string `json:"nombre"`
			Genero      string `json:"genero"`
			Popularidad string `json:"popularidad"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			escribirError(w, http.StatusBadRequest, "cuerpo JSON invalido")
			return
		}
		actualizada, err := s.catalogo.ActualizarSerie(id, req.Nombre, req.Genero, req.Popularidad)
		if err != nil {
			codigo := http.StatusBadRequest
			if strings.Contains(err.Error(), "no se encontro") {
				codigo = http.StatusNotFound
			}
			escribirError(w, codigo, err.Error())
			return
		}
		s.auditoria.Registrar("ACTUALIZAR_SERIE", "Serie actualizada ID "+strconv.Itoa(id))
		escribirJSON(w, http.StatusOK, actualizada.AJSON())

	case http.MethodDelete:
		if err := s.catalogo.EliminarSerie(id); err != nil {
			escribirError(w, http.StatusNotFound, err.Error())
			return
		}
		s.auditoria.Registrar("ELIMINAR_SERIE", "Serie eliminada ID "+strconv.Itoa(id))
		escribirJSON(w, http.StatusOK, map[string]interface{}{
			"mensaje": "serie eliminada correctamente",
			"id":      id,
		})

	default:
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
	}
}

// 7. GET /api/planes  |  8. POST /api/planes
func (s *Servidor) manejarPlanesColeccion(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.muPlanes.RLock()
		ids := make([]int, 0, len(s.planesActivos))
		for id := range s.planesActivos {
			ids = append(ids, id)
		}
		sort.Ints(ids)

		listaDTO := make([]planes.PlanJSON, 0, len(ids))
		listaInterfaces := make([]planes.CalculadorPlan, 0, len(ids))
		for _, id := range ids {
			p := s.planesActivos[id]
			listaDTO = append(listaDTO, p.AJSON(id))
			listaInterfaces = append(listaInterfaces, p)
		}
		s.muPlanes.RUnlock()

		ingresoTotal := planes.CalcularIngresoTotal(listaInterfaces)
		escribirJSON(w, http.StatusOK, map[string]interface{}{
			"total_planes":        len(listaDTO),
			"ingreso_mensual_usd": ingresoTotal,
			"planes":              listaDTO,
		})

	case http.MethodPost:
		var req struct {
			Usuario  string `json:"usuario"`
			Tipo     string `json:"tipo"`
			Perfiles int    `json:"perfiles"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			escribirError(w, http.StatusBadRequest, "cuerpo JSON invalido")
			return
		}

		tipo := strings.ToLower(strings.TrimSpace(req.Tipo))
		if tipo == "" {
			tipo = "personalizado"
		}

		var nuevoPlan planes.CalculadorPlan
		var err error

		switch tipo {
		case "personalizado":
			nuevoPlan, err = planes.NuevoPlan(req.Usuario)
		case "familiar":
			perfiles := req.Perfiles
			if perfiles == 0 {
				perfiles = 2
			}
			nuevoPlan, err = planes.NuevoPlanFamiliar(req.Usuario, perfiles)
		default:
			escribirError(w, http.StatusBadRequest, "tipo de plan invalido: use 'personalizado' o 'familiar'")
			return
		}

		if err != nil {
			escribirError(w, http.StatusBadRequest, err.Error())
			return
		}

		s.muPlanes.Lock()
		idAsignado := s.siguienteIDPln
		s.planesActivos[idAsignado] = nuevoPlan
		s.siguienteIDPln++
		s.muPlanes.Unlock()

		s.auditoria.Registrar("CREAR_PLAN", planes.InspeccionarPlan(nuevoPlan))
		escribirJSON(w, http.StatusCreated, nuevoPlan.AJSON(idAsignado))

	default:
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
	}
}

// 9. GET /api/planes/{id}
// 10. POST /api/planes/{id}/series
// 11. DELETE /api/planes/{id}/series/{serie_id}
// 12. DELETE /api/planes/{id}
func (s *Servidor) manejarPlanPorID(w http.ResponseWriter, r *http.Request) {
	ruta := strings.TrimPrefix(r.URL.Path, "/api/planes/")
	ruta = strings.Trim(ruta, "/")
	partes := strings.Split(ruta, "/")

	if len(partes) == 0 || partes[0] == "" {
		escribirError(w, http.StatusBadRequest, "ID de plan requerido")
		return
	}

	planID, err := strconv.Atoi(partes[0])
	if err != nil || planID <= 0 {
		escribirError(w, http.StatusBadRequest, "ID de plan invalido")
		return
	}

	// Subruta: /api/planes/{id}/series o /api/planes/{id}/series/{serie_id}
	if len(partes) >= 2 && partes[1] == "series" {
		s.manejarSeriesEnPlan(w, r, planID, partes)
		return
	}

	if len(partes) != 1 {
		escribirError(w, http.StatusNotFound, "ruta no encontrada")
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.muPlanes.RLock()
		plan, existe := s.planesActivos[planID]
		s.muPlanes.RUnlock()
		if !existe {
			escribirError(w, http.StatusNotFound, "no se encontro ningun plan con ese ID")
			return
		}
		escribirJSON(w, http.StatusOK, plan.AJSON(planID))

	case http.MethodDelete:
		s.muPlanes.Lock()
		_, existe := s.planesActivos[planID]
		if existe {
			delete(s.planesActivos, planID)
		}
		s.muPlanes.Unlock()
		if !existe {
			escribirError(w, http.StatusNotFound, "no se encontro ningun plan con ese ID")
			return
		}
		s.auditoria.Registrar("ELIMINAR_PLAN", "Plan eliminado ID "+strconv.Itoa(planID))
		escribirJSON(w, http.StatusOK, map[string]interface{}{
			"mensaje": "plan eliminado correctamente",
			"id":      planID,
		})

	default:
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
	}
}

func (s *Servidor) manejarSeriesEnPlan(w http.ResponseWriter, r *http.Request, planID int, partes []string) {
	switch r.Method {
	case http.MethodPost:
		if len(partes) != 2 {
			escribirError(w, http.StatusNotFound, "ruta invalida para agregar serie")
			return
		}
		var req struct {
			SerieID int `json:"serie_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			escribirError(w, http.StatusBadRequest, "cuerpo JSON invalido")
			return
		}

		serie, err := s.catalogo.ObtenerSeriePorID(req.SerieID)
		if err != nil {
			escribirError(w, http.StatusNotFound, err.Error())
			return
		}

		s.muPlanes.Lock()
		plan, existe := s.planesActivos[planID]
		if !existe {
			s.muPlanes.Unlock()
			escribirError(w, http.StatusNotFound, "no se encontro ningun plan con ese ID")
			return
		}
		errAgregar := plan.AgregarSerie(serie)
		dto := plan.AJSON(planID)
		s.muPlanes.Unlock()

		if errAgregar != nil {
			escribirError(w, http.StatusBadRequest, errAgregar.Error())
			return
		}

		s.auditoria.Registrar("AGREGAR_SERIE_PLAN", "Serie "+serie.Nombre()+" agregada al plan "+strconv.Itoa(planID))
		escribirJSON(w, http.StatusOK, dto)

	case http.MethodDelete:
		if len(partes) != 3 {
			escribirError(w, http.StatusBadRequest, "debe indicar el ID de la serie a eliminar")
			return
		}
		serieID, err := strconv.Atoi(partes[2])
		if err != nil || serieID <= 0 {
			escribirError(w, http.StatusBadRequest, "ID de serie invalido")
			return
		}

		s.muPlanes.Lock()
		plan, existe := s.planesActivos[planID]
		if !existe {
			s.muPlanes.Unlock()
			escribirError(w, http.StatusNotFound, "no se encontro ningun plan con ese ID")
			return
		}
		errEliminar := plan.EliminarSerie(serieID)
		dto := plan.AJSON(planID)
		s.muPlanes.Unlock()

		if errEliminar != nil {
			escribirError(w, http.StatusBadRequest, errEliminar.Error())
			return
		}

		s.auditoria.Registrar("ELIMINAR_SERIE_PLAN", "Serie ID "+strconv.Itoa(serieID)+" eliminada del plan "+strconv.Itoa(planID))
		escribirJSON(w, http.StatusOK, dto)

	default:
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
	}
}

// 13. GET /api/auditoria
func (s *Servidor) manejarAuditoria(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		escribirError(w, http.StatusMethodNotAllowed, "metodo no permitido")
		return
	}
	historial := s.auditoria.ObtenerHistorial()
	escribirJSON(w, http.StatusOK, map[string]interface{}{
		"total_eventos": s.auditoria.TotalEventos(),
		"eventos":       historial,
	})
}
