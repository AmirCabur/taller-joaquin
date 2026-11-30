package main

import (
	"os"
)

// DBConfig contiene la configuración de la base de datos
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	DSN      string
}

// CargarDBConfig lee las variables de entorno y devuelve la configuración
func CargarDBConfig() DBConfig {
	cfg := DBConfig{
		Host:     getEnv("DB_HOST", "127.0.0.1"),
		Port:     getEnv("DB_PORT", "3306"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		Name:     getEnv("DB_NAME", "objetos_perdidos"),
	}

	// Construir DSN si no se proporciona directamente
	dsn := getEnv("DB_DSN", "")
	if dsn == "" {
		dsn = cfg.User + ":" + cfg.Password + "@tcp(" + cfg.Host + ":" + cfg.Port + ")/" + cfg.Name + "?parseTime=true"
	}
	cfg.DSN = dsn

	return cfg
}

// getEnv obtiene una variable de entorno o devuelve un valor por defecto
func getEnv(key, defaultValue string) string {
	if valor, existe := os.LookupEnv(key); existe {
		return valor
	}
	return defaultValue
}
