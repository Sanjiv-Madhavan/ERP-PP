package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/sanjivmadhavan/ERP-PP/internal/db"
	"github.com/sanjivmadhavan/ERP-PP/internal/http/handlers"
)

func main() {
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		log.Fatal("POSTGRES_DSN not set")
	}

	sqldb, err := db.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer sqldb.Close()

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)

	// health
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := sqldb.Ping(); err != nil {
			http.Error(w, "not ready", 503)
			return
		}
		w.Write([]byte("ready"))
	})

	// read-first endpoints (no auth yet)
	r.Get("/plants", handlers.ListPlants(sqldb))
	r.Get("/materials", handlers.ListMaterials(sqldb))                // ?plant=P100
	r.Get("/boms/{materialCode}/explode", handlers.BOMExplode(sqldb)) // ?plant=P100&qty=1
	r.Get("/mrp/md04", handlers.MD04(sqldb))                          // ?plant=P100&material=DRINK-100
	r.Get("/mm03", handlers.ValidateListBOMHeaderComponents(handlers.ListBOMHeaderComponents(sqldb)))
	r.Get("/mrp/shortages", handlers.ShortageHandler(sqldb))
	r.Get("/mrp/run", handlers.CreateShortageProposal(sqldb))

	addr := ":8080"
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
