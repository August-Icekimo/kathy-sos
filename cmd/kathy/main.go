package main

import (
	"github.com/August-Icekimo/kathy-sos/internal/api"
	"github.com/August-Icekimo/kathy-sos/web"
	"io/fs"
	"log"
	"net/http"
	"time"
)

func main() {
	assets, err := fs.Sub(web.Assets, "dist")
	if err != nil {
		log.Fatal(err)
	}
	srv := http.Server{Addr: "127.0.0.1:8098", Handler: api.Handler(assets), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Kathy demo http://%s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
