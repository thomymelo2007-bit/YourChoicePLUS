package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"YourChoicePLUS/catalogo"
	"YourChoicePLUS/concurrencia"
)

func crearServidorPrueba() (*Servidor, *concurrencia.MonitorAuditoria) {
	cat := catalogo.NuevoCatalogo()
	aud := concurrencia.NuevoMonitorAuditoria(32)
	return NuevoServidor(cat, aud), aud
}

func TestEndpointsSaludYSeries(t *testing.T) {
	srv, aud := crearServidorPrueba()
	defer aud.Cerrar()

	// 1. GET /api/salud
	req := httptest.NewRequest(http.MethodGet, "/api/salud", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/salud devolvio %d, se esperaba 200", rec.Code)
	}

	// 2. GET /api/series
	reqSeries := httptest.NewRequest(http.MethodGet, "/api/series?popularidad=Alta", nil)
	recSeries := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recSeries, reqSeries)
	if recSeries.Code != http.StatusOK {
		t.Fatalf("GET /api/series devolvio %d, se esperaba 200", recSeries.Code)
	}

	// 3. POST /api/series
	cuerpo := bytes.NewBufferString(`{"nombre":"The Last of Us","genero":"Drama","popularidad":"Alta"}`)
	reqCrear := httptest.NewRequest(http.MethodPost, "/api/series", cuerpo)
	recCrear := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recCrear, reqCrear)
	if recCrear.Code != http.StatusCreated {
		t.Fatalf("POST /api/series devolvio %d, se esperaba 201", recCrear.Code)
	}

	var creada catalogo.SerieJSON
	if err := json.Unmarshal(recCrear.Body.Bytes(), &creada); err != nil {
		t.Fatalf("error decodificando JSON de serie creada: %v", err)
	}
	if creada.ID != 11 || creada.PrecioUSD != 12.0 {
		t.Fatalf("datos inesperados en serie creada: %+v", creada)
	}
}

func TestFlujoPlanesYConcurrencia(t *testing.T) {
	srv, aud := crearServidorPrueba()
	defer aud.Cerrar()

	// Crear Plan Familiar
	bodyPlan := bytes.NewBufferString(`{"usuario":"Ana","tipo":"familiar","perfiles":3}`)
	reqPlan := httptest.NewRequest(http.MethodPost, "/api/planes", bodyPlan)
	recPlan := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recPlan, reqPlan)
	if recPlan.Code != http.StatusCreated {
		t.Fatalf("POST /api/planes devolvio %d, se esperaba 201", recPlan.Code)
	}

	// Agregar Serie ID 1 (Breaking Bad, $12 -> 15% dto = $10.20) al Plan ID 3
	bodyAdd := bytes.NewBufferString(`{"serie_id":1}`)
	reqAdd := httptest.NewRequest(http.MethodPost, "/api/planes/3/series", bodyAdd)
	recAdd := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recAdd, reqAdd)
	if recAdd.Code != http.StatusOK {
		t.Fatalf("POST /api/planes/3/series devolvio %d, se esperaba 200", recAdd.Code)
	}

	// Consultar Auditoria
	reqAud := httptest.NewRequest(http.MethodGet, "/api/auditoria", nil)
	recAud := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recAud, reqAud)
	if recAud.Code != http.StatusOK {
		t.Fatalf("GET /api/auditoria devolvio %d, se esperaba 200", recAud.Code)
	}
}
