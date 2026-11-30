package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type App struct {
	DB       *sql.DB
	mu       sync.Mutex
	requests map[string][]time.Time
}

func nuevaApp(db *sql.DB) *App {
	return &App{
		DB:       db,
		requests: make(map[string][]time.Time),
	}
}

func responderJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// Middleware anti-spam: maximo 5 publicaciones por minuto por IP
func (a *App) rateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		ahora := time.Now()
		ventana := time.Minute

		a.mu.Lock()
		historial := a.requests[ip]
		var recientes []time.Time
		for _, t := range historial {
			if ahora.Sub(t) < ventana {
				recientes = append(recientes, t)
			}
		}

		if len(recientes) >= 5 {
			a.requests[ip] = recientes
			a.mu.Unlock()
			responderJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "Limite de publicaciones excedido. Intente en un minuto.",
			})
			return
		}

		a.requests[ip] = append(recientes, ahora)
		a.mu.Unlock()

		next(w, r)
	}
}

// GET /api/objetos - Lista el muro sin exponer detalle_oculto
func (a *App) listarObjetos(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, usuario_reporta_id, titulo, descripcion_publica, 
		       lugar_hallazgo, bloque_clase, fecha_hallazgo, foto_url, estado
		FROM objetos_encontrados
		WHERE estado != 'devuelto'
		ORDER BY creado_en DESC`

	rows, err := a.DB.Query(query)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	objetos := []ObjetoEncontrado{}
	for rows.Next() {
		var o ObjetoEncontrado
		err := rows.Scan(
			&o.ID, &o.UsuarioReportaID, &o.Titulo, &o.DescripcionPublica,
			&o.LugarHallazgo, &o.BloqueClase, &o.FechaHallazgo, &o.FotoURL, &o.Estado,
		)
		if err != nil {
			responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		objetos = append(objetos, o)
	}

	responderJSON(w, http.StatusOK, objetos)
}

// POST /api/objetos - Publica un objeto encontrado
func (a *App) crearObjeto(w http.ResponseWriter, r *http.Request) {
	var o ObjetoEncontrado
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalido"})
		return
	}

	if o.Titulo == "" || o.DescripcionPublica == "" || o.DetalleOculto == "" || o.UsuarioReportaID == 0 {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "Faltan campos obligatorios"})
		return
	}

	query := `
		INSERT INTO objetos_encontrados 
		(usuario_reporta_id, titulo, descripcion_publica, detalle_oculto, lugar_hallazgo, bloque_clase, fecha_hallazgo, foto_url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := a.DB.Exec(query,
		o.UsuarioReportaID, o.Titulo, o.DescripcionPublica, o.DetalleOculto,
		o.LugarHallazgo, o.BloqueClase, o.FechaHallazgo, o.FotoURL,
	)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	id, _ := res.LastInsertId()
	o.ID = int(id)
	o.Estado = "disponible"
	o.DetalleOculto = ""

	responderJSON(w, http.StatusCreated, o)
}

// POST /api/reclamos - Crea un reclamo de propiedad
func (a *App) crearReclamo(w http.ResponseWriter, r *http.Request) {
	var rec Reclamo
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalido"})
		return
	}

	if rec.UsuarioReclamaID == 0 || rec.DescripcionPrueba == "" {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "Usuario y descripcion de prueba son obligatorios"})
		return
	}

	query := `
		INSERT INTO reclamos (objeto_id, usuario_reclama_id, descripcion_prueba, lugar_perdida, fecha_perdida, foto_prueba_url)
		VALUES (?, ?, ?, ?, ?, ?)`

	res, err := a.DB.Exec(query,
		rec.ObjetoID, rec.UsuarioReclamaID, rec.DescripcionPrueba,
		rec.LugarPerdida, rec.FechaPerdida, rec.FotoPruebaURL,
	)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	id, _ := res.LastInsertId()
	rec.ID = int(id)
	rec.Estado = "pendiente"

	responderJSON(w, http.StatusCreated, rec)
}

// PUT /api/reclamos/{id}/verificar - Aprueba o rechaza propiedad
func (a *App) verificarReclamo(w http.ResponseWriter, r *http.Request) {
	reclamoID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "ID invalido"})
		return
	}

	var body struct {
		Aprobado bool `json:"aprobado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalido"})
		return
	}

	nuevoEstado := "rechazado"
	if body.Aprobado {
		nuevoEstado = "aprobado"
	}

	_, err = a.DB.Exec("UPDATE reclamos SET estado = ? WHERE id = ?", nuevoEstado, reclamoID)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if body.Aprobado {
		_, _ = a.DB.Exec(`
			UPDATE objetos_encontrados o
			JOIN reclamos r ON r.objeto_id = o.id
			SET o.estado = 'en_verificacion'
			WHERE r.id = ?`, reclamoID)
	}

	responderJSON(w, http.StatusOK, map[string]string{"estado": nuevoEstado})
}

// Verifica si el reclamo esta aprobado y si el usuario participa en el
func (a *App) validarAccesoChat(reclamoID int, usuarioID int) (bool, string) {
	var estado string
	var reclamanteID int
	var reportanteID sql.NullInt64

	query := `
		SELECT r.estado, r.usuario_reclama_id, o.usuario_reporta_id
		FROM reclamos r
		LEFT JOIN objetos_encontrados o ON r.objeto_id = o.id
		WHERE r.id = ?`

	err := a.DB.QueryRow(query, reclamoID).Scan(&estado, &reclamanteID, &reportanteID)
	if err != nil {
		return false, "Reclamo no encontrado"
	}

	if estado != "aprobado" {
		return false, "Acceso denegado: el reclamo aun no fue aprobado"
	}

	esReclamante := usuarioID == reclamanteID
	esReportante := reportanteID.Valid && usuarioID == int(reportanteID.Int64)

	if !esReclamante && !esReportante {
		return false, "Acceso denegado: no participas en este reclamo"
	}

	return true, ""
}

// GET /api/reclamos/{id}/chat
func (a *App) obtenerMensajesChat(w http.ResponseWriter, r *http.Request) {
	reclamoID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "ID invalido"})
		return
	}

	usuarioID, _ := strconv.Atoi(r.Header.Get("X-User-ID"))
	if ok, motivo := a.validarAccesoChat(reclamoID, usuarioID); !ok {
		responderJSON(w, http.StatusForbidden, map[string]string{"error": motivo})
		return
	}

	rows, err := a.DB.Query(
		"SELECT id, reclamo_id, emisor_id, contenido, enviado_en FROM mensajes_chat WHERE reclamo_id = ? ORDER BY enviado_en ASC",
		reclamoID,
	)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	mensajes := []MensajeChat{}
	for rows.Next() {
		var m MensajeChat
		if err := rows.Scan(&m.ID, &m.ReclamoID, &m.EmisorID, &m.Contenido, &m.EnviadoEn); err == nil {
			mensajes = append(mensajes, m)
		}
	}

	responderJSON(w, http.StatusOK, mensajes)
}

// POST /api/reclamos/{id}/chat
func (a *App) enviarMensajeChat(w http.ResponseWriter, r *http.Request) {
	reclamoID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "ID invalido"})
		return
	}

	usuarioID, _ := strconv.Atoi(r.Header.Get("X-User-ID"))
	if ok, motivo := a.validarAccesoChat(reclamoID, usuarioID); !ok {
		responderJSON(w, http.StatusForbidden, map[string]string{"error": motivo})
		return
	}

	var msg MensajeChat
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil || msg.Contenido == "" {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "Mensaje vacio o invalido"})
		return
	}

	res, err := a.DB.Exec(
		"INSERT INTO mensajes_chat (reclamo_id, emisor_id, contenido) VALUES (?, ?, ?)",
		reclamoID, usuarioID, msg.Contenido,
	)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	id, _ := res.LastInsertId()
	msg.ID = int(id)
	msg.ReclamoID = reclamoID
	msg.EmisorID = usuarioID

	responderJSON(w, http.StatusCreated, msg)
}

// PUT /api/objetos/{id}/entregar - Cierra el ciclo marcando el objeto como devuelto
func (a *App) marcarEntregado(w http.ResponseWriter, r *http.Request) {
	objetoID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "ID invalido"})
		return
	}

	var body struct {
		EntregadoAID int `json:"entregado_a_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.EntregadoAID == 0 {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "Debe indicar entregado_a_id"})
		return
	}

	_, err = a.DB.Exec(
		"UPDATE objetos_encontrados SET estado = 'devuelto', entregado_a_id = ? WHERE id = ?",
		body.EntregadoAID, objetoID,
	)
	if err != nil {
		responderJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{"estado": "devuelto"})
}
