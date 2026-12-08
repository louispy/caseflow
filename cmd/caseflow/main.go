// Command caseflow runs the Caseflow CS ticketing service and its web page.
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"

	"caseflow/internal/alerts"
	"caseflow/internal/kit"
	"caseflow/internal/parcel"
	"caseflow/internal/seed"
	"caseflow/internal/ticket"
	"caseflow/internal/web"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	dataDir := flag.String("data", "data", "folder with the seed files")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	clock := kit.SystemClock{}

	parcels := parcel.NewStore()
	ticketStore := ticket.NewStore()
	tickets := ticket.NewService(ticketStore, clock)
	demo := seed.New(*dataDir, clock, parcels, ticketStore, tickets)
	if err := demo.Load(); err != nil {
		log.Error("load demo data", "err", err)
		os.Exit(1)
	}
	runner := alerts.NewRunner(parcels, tickets, clock, alerts.All())

	rt := kit.NewRouter(log)
	parcel.Routes(rt, parcels)
	ticket.Routes(rt, tickets)
	alerts.Routes(rt, runner)
	seed.Routes(rt, demo)
	web.Routes(rt)

	log.Info("caseflow is running", "url", "http://localhost"+*addr)
	if err := http.ListenAndServe(*addr, rt); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
