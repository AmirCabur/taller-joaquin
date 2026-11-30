package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type ObjetoEncontrado struct {
	ID              int    `json:"id"`
	FechaYHorario   string `json:"fecha_y_horario"`
	Donde           string `json:"donde"`
	QuienLoEncontro string `json:"quien_lo_encontro"`
	Descripcion     string `json:"descripcion"`
	Foto            string `json:"foto"`
	Reclamo         bool   `json:"reclamo"`
}

var db *sql.DB

func main() {
	var err error
	dsn := "pamilu:pam123456@tcp(10.9.120.5:3306)/PAMILU"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error al abrir la base de datos: ", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("No se pudo conectar a MariaDB: ", err)
	}
	fmt.Println("¡Conexión exitosa a la Base de Datos!")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /objetos", obtenerObjetosEncontrados)
	mux.HandleFunc("POST /objetos", crearObjetoEncontrado)

	fmt.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func obtenerObjetosEncontrados(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, fecha_y_horario, donde, quien_lo_encontro, descripcion, foto, reclamo FROM objetos_encontrados")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var lista []ObjetoEncontrado
	for rows.Next() {
		var o ObjetoEncontrado
		if err := rows.Scan(&o.ID, &o.FechaYHorario, &o.Donde, &o.QuienLoEncontro, &o.Descripcion, &o.Foto, &o.Reclamo); err != nil {
			continue
		}
		lista = append(lista, o)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func crearObjetoEncontrado(w http.ResponseWriter, r *http.Request) {
	var o ObjetoEncontrado
	err := json.NewDecoder(r.Body).Decode(&o)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := "INSERT INTO objetos_encontrados (fecha_y_horario, donde, quien_lo_encontro, descripcion, foto, reclamo) VALUES (?, ?, ?, ?, ?, ?)"
	result, err := db.Exec(query, o.FechaYHorario, o.Donde, o.QuienLoEncontro, o.Descripcion, o.Foto, false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	idGenerado, _ := result.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"mensaje": "Objeto publicado con éxito",
		"id":      idGenerado,
	})
}
