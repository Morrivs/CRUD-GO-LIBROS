package model

type Libro struct {
	ID     int    `json:"id"` //lo convierte en un objeto json
	Titulo string `json:"title"`
	Autor  string `json:"author"`
}
