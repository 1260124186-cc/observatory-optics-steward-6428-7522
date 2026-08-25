package main

import (
	"flag"
	"log"
	"net/http"
	"observatory-optics-steward/internal/api"
	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/config"
)

func main() {
	defaults := config.Default()
	addr := flag.String("addr", defaults.Address, "HTTP listen address")
	flag.Parse()
	application := app.NewDemo()
	server := &http.Server{Addr: *addr, Handler: api.NewServer(application).Routes()}
	log.Printf("observatory optics steward listening on %s", *addr)
	log.Fatal(server.ListenAndServe())
}
