package models

type Book struct {
	ID int `json:"id"`
	Title string `json:"title"`
}
type NewBook struct{
	Title string `json:"title"`
}
