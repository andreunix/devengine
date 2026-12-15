// Command mini-erp runs a local, in-memory parts inventory demo.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/andreunix/devengine/engine"
)

type part struct {
	SKU   string
	Stock int
	Sold  int
}

func newApp() *engine.Engine {
	app := engine.New(engine.WithProfile(engine.ProfileHTTP), engine.WithAddress("127.0.0.1:8080"))
	var mu sync.Mutex
	parts := make(map[string]part)

	handle := func(w http.ResponseWriter, r *http.Request) {
		sku := r.PathValue("sku")
		mu.Lock()
		defer mu.Unlock()
		p, exists := parts[sku]
		if r.Method == http.MethodPut {
			if !exists {
				p = part{SKU: sku}
				parts[sku] = p
			}
		} else if !exists {
			http.Error(w, "unknown part", http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPost {
			n, err := strconv.Atoi(r.URL.Query().Get("qty"))
			if err != nil || n < 1 || n > 1000000 {
				http.Error(w, "qty must be 1 to 1000000", http.StatusBadRequest)
				return
			}
			if r.PathValue("action") == "receive" {
				if p.Stock > 1000000-n {
					http.Error(w, "stock limit exceeded", http.StatusConflict)
					return
				}
				p.Stock += n
			} else {
				if n > p.Stock {
					http.Error(w, "insufficient stock", http.StatusConflict)
					return
				}
				p.Stock -= n
				p.Sold += n
			}
			parts[sku] = p
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(p)
	}
	app.HandleFunc("PUT /parts/{sku}", handle)
	app.HandleFunc("GET /parts/{sku}", handle)
	app.HandleFunc("POST /parts/{sku}/{action}", func(w http.ResponseWriter, r *http.Request) {
		switch r.PathValue("action") {
		case "receive", "sell":
			handle(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	return app
}

func main() {
	if err := newApp().Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
