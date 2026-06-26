package main

import (
	"log"
	"net/http"
)

func setupAPI() {
	manager := NewManager()

	http.Handle("/", http.FileServer(http.Dir("./services/testFE")))
	http.HandleFunc("/login", manager.loginHandler)
	http.HandleFunc("/ws", manager.serveWS)
}

func main() {
	setupAPI()
	log.Fatal(http.ListenAndServe(":8080", nil))
}
