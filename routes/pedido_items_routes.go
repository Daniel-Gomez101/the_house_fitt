package routes

import (
	"the_house_fitt_api/controllers"
	"github.com/gorilla/mux"
)

func PedidoItemsRoutes(r *mux.Router) {
	r.HandleFunc("/pedido-items", controllers.GetAllPedidoItems).Methods("GET")
	r.HandleFunc("/pedido-items/{id}", controllers.GetPedidoItemByID).Methods("GET")
	r.HandleFunc("/pedido-items", controllers.CreatePedidoItem).Methods("POST")
	r.HandleFunc("/pedido-items/{id}", controllers.UpdatePedidoItem).Methods("PUT")
	r.HandleFunc("/pedido-items/{id}", controllers.PatchPedidoItem).Methods("PATCH")
	r.HandleFunc("/pedido-items/{id}", controllers.DeletePedidoItem).Methods("DELETE")
}