package main

import (
	"log"
	"net/http"
	"API_GO_CRUD/config"
	"api_go_crud/routes"
	"github.com/gorilla/mux"
)

// middleware para manejar CORS (software intermedio)
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	config.ConnectDB() // Conectar a la base de datos
	r := mux.NewRouter() // Crear un nuevo router

	routes.CategoriasRoutes(r)
	routes.ProductosRoutes(r)
	routes.ResenasRoutes(r)
	routes.CarritoRoutes(r)
	routes.CarritoItemsRoutes(r)
	routes.PedidosRoutes(r)
	routes.PedidoItemsRoutes(r)

	log.Println("Servidor iniciado en el puerto :8082")
	http.ListenAndServe(":8082", enableCORS(r))
}