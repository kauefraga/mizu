package server

import (
	_ "embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/kauefraga/mizu/web"
)

func CreateMux() *http.ServeMux {
	mux := http.NewServeMux()

	statisFS, err := fs.Sub(web.StaticFiles, "static")
	if err != nil {
		log.Fatalln(err)
	}

	mux.Handle(
		"GET /static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.FS(statisFS)),
		),
	)

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("|> [GET] / 200")
		http.ServeFileFS(w, r, web.StaticFiles, "index.html")
	})

	mux.HandleFunc("GET /faq", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("|> [GET] /faq 200")
		http.ServeFileFS(w, r, web.StaticFiles, "faq.html")
	})

	return mux
}

func CreateServer(mux *http.ServeMux, c *Config) *http.Server {
	s := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", c.Host, c.Port),
		Handler:           mux,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return s
}
