 package config

import (
	"database/sql"
	"fmt"
	"log"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	host     := "localhost"
	port     := 5432
	user     := "postgres"
	password := "postgres"
	dbname   := "the_house_fitt"

	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable search_path=tienda",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("Error al verificar la conexión: %v", err)
	}

	fmt.Println("Conexión a the_house_fitt exitosa!")
	DB = db
}