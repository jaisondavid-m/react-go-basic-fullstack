package main

import (
	"library/config"
	"library/routes"
)
func main(){
	config.Connect()
	defer config.DB.Close()

	r:=routes.SetUpRouter()
	r.Run(":8000")
}