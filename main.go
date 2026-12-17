package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/nickpetrovic/p2-test/tally"
)

func main() {
	address := os.Getenv("TALLY_ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}

	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(tally.NewPoll("tea", "coffee", "water")),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}

func newHandler(poll *tally.Poll) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /votes/{option}", func(w http.ResponseWriter, r *http.Request) {
		err := poll.Vote(r.PathValue("option"))
		if errors.Is(err, tally.ErrUnknownOption) {
			http.Error(w, "unknown option", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /results", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(poll.Results()); err != nil {
			log.Printf("write the results: %v", err)
		}
	})

	mux.HandleFunc("GET /leaderboard", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(poll.Top(limit)); err != nil {
			log.Printf("write the leaderboard: %v", err)
		}
	})

	return mux
}
