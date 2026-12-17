package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nickpetrovic/p2-test/tally"
)

func TestHandler_CountsAVoteAndReportsIt(t *testing.T) {
	t.Parallel()

	handler := newHandler(tally.NewPoll("tea", "coffee"))

	vote := httptest.NewRecorder()
	handler.ServeHTTP(vote, httptest.NewRequest(http.MethodPost, "/votes/tea", nil))

	if vote.Code != http.StatusNoContent {
		t.Fatalf("POST /votes/tea = %d, want %d", vote.Code, http.StatusNoContent)
	}

	results := httptest.NewRecorder()
	handler.ServeHTTP(results, httptest.NewRequest(http.MethodGet, "/results", nil))

	var counts map[string]int
	if err := json.NewDecoder(results.Body).Decode(&counts); err != nil {
		t.Fatalf("decode the results: %v", err)
	}

	if counts["tea"] != 1 || counts["coffee"] != 0 {
		t.Fatalf("GET /results = %v, want tea 1 and coffee 0", counts)
	}
}

func TestHandler_RefusesAnUnknownOption(t *testing.T) {
	t.Parallel()

	handler := newHandler(tally.NewPoll("tea"))

	vote := httptest.NewRecorder()
	handler.ServeHTTP(vote, httptest.NewRequest(http.MethodPost, "/votes/water", nil))

	if vote.Code != http.StatusNotFound {
		t.Fatalf("POST /votes/water = %d, want %d", vote.Code, http.StatusNotFound)
	}
}
