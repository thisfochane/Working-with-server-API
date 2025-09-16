package server

import (
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"

	_ "modernc.org/sqlite"
)

func RunServer(webDir string) error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = ":8080"
	} else if port[0] != ':' {
		port = ":" + port
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Server started at http://localhost%s\n", port)
	return http.ListenAndServe(port, nil)
}
