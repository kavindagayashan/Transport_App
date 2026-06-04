package main

import (
	"log"
	db "myproject/config"
	"myproject/routes"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

    db.Connect()

    r := mux.NewRouter()

	routes.RegisterRoutes(r)

    log.Println("Server running on 8080")

    http.ListenAndServe(":8080", r)
}