package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimitAntiSpam(t *testing.T) {
	app := nuevaApp(nil)
	handler := app.rateLimitMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	for i := 1; i <= 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/objetos", nil)
		req.RemoteAddr = "192.168.1.50:1234"
		rec := httptest.NewRecorder()
		handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("Peticion %d fallo: esperaba 200, obtuvo %d", i, rec.Code)
		}
	}

	// La sexta peticion en el mismo minuto debe ser bloqueada con 429
	req := httptest.NewRequest(http.MethodPost, "/api/objetos", nil)
	req.RemoteAddr = "192.168.1.50:1234"
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("Esperaba bloqueo 429 Too Many Requests, obtuvo %d", rec.Code)
	}
}

func TestValidacionCamposCrearObjeto(t *testing.T) {
	app := nuevaApp(nil)
	bodyIncompleto := []byte(`{"titulo": "Cartuchera azul"}`)

	req := httptest.NewRequest(http.MethodPost, "/api/objetos", bytes.NewBuffer(bodyIncompleto))
	rec := httptest.NewRecorder()

	app.crearObjeto(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Esperaba 400 Bad Request por campos faltantes, obtuvo %d", rec.Code)
	}
}
