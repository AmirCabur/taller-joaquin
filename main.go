package main

import (
	"log"
	"net/http"
)

func configurarRutas(app *App) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/objetos", app.listarObjetos)
	mux.HandleFunc("POST /api/objetos", app.rateLimitMiddleware(app.crearObjeto))
	mux.HandleFunc("POST /api/reclamos", app.crearReclamo)
	mux.HandleFunc("PUT /api/reclamos/{id}/verificar", app.verificarReclamo)
	mux.HandleFunc("GET /api/reclamos/{id}/chat", app.obtenerMensajesChat)
	mux.HandleFunc("POST /api/reclamos/{id}/chat", app.enviarMensajeChat)
	mux.HandleFunc("PUT /api/objetos/{id}/entregar", app.marcarEntregado)

	return mux
}

func main() {
	cfg := CargarDBConfig()

	log.Printf("Conectando a %s@%s:%s/%s...", cfg.User, cfg.Host, cfg.Port, cfg.Name)

	db, err := conectarDB(cfg.DSN)
	if err != nil {
		log.Fatalf("Error conectando a MariaDB: %v", err)
	}
	defer db.Close()

	app := nuevaApp(db)
	mux := configurarRutas(app)

	log.Println("Servidor corriendo en http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
