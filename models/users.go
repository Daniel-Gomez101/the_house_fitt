package models

type User struct {
	ID       int   `json:"id"` // campo id 
	Name    string `json:"name"`
	Email    string `json:"email"`
	Age string `json:"age"`
	Activo bool  `json:"activo"`
}