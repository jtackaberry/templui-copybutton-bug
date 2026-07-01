package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/templui/templui/utils"
)

func main() {
	mux := http.NewServeMux()

	utils.UseUnminifiedScripts = true
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := Page().Render(context.Background(), w); err != nil {
			http.Error(w, fmt.Sprintf("render error: %v", err), http.StatusInternalServerError)
		}
	})

	mux.Handle("GET /assets/css/{asset...}", http.StripPrefix("/assets/css/", http.FileServer(http.Dir("assets/css"))))
	utils.SetupScriptRoutes(mux, true)

	addr := ":18082"
	log.Printf("serving repro on port %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
