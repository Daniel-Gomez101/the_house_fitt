package config

import (
	"database/sql"  // para conexiones con sql
	"fmt"
	"log" // imprimir y manejar errores
	_ "github.com/lib/pq" // driver de PostgreSQL
)

var DB *sql.DB // DB es una variable global que representa la conexión a la base de datos

// ConnectDB establece conexión con PostgreSQL
func ConnectDB() {
	// variables para la conexion
	host     := "localhost"
	port     := 5432
	user     := "postgres"
	password := "postgres"
	dbname   := "the_house_fitt"

	// cadena de conexion
	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable search_path=tienda",
		host, port, user, password, dbname,
	)

	// Abrir conexión a la base de datos
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}

	// Verificar la conexión
	err = db.Ping()
	if err != nil {
		log.Fatalf("Error al verificar la conexión a la base de datos: %v", err)
	}

	fmt.Println(" Conexión a la base de datos exitosa! (the_house_fitt / tienda)")
	DB = db // Asignar la conexión a la variable global
}