package main

import (
	"log"
	"net/http"
	"template/controller"
)

func main() {
	http.HandleFunc("/", controller.HomePageHandler)
	http.HandleFunc("/code", controller.CodePageHandler)
	http.ListenAndServe(":8081", nil)
	log.Println("Server started at :8081")
}
