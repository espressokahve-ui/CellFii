package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"cellfi/engine"
)

//go:embed index.html
var indexHTML []byte

var ledger = engine.NewLedger()

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

type req struct {
	Participant string `json:"participant"`
	Cell        string `json:"cell"`
	Amount      string `json:"amount"`
}

func (r req) amt() (engine.Amount, error) {
	if r.Amount == "" {
		return 0, fmt.Errorf("amount required")
	}
	return strconv.ParseUint(r.Amount, 10, 64)
}

func decode(r *http.Request) (req, error) {
	var q req
	err := json.NewDecoder(r.Body).Decode(&q)
	return q, err
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, ledger.Snapshot())
	})
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, ledger.Events())
	})
	mux.HandleFunc("/api/verify", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]bool{"chainOk": ledger.VerifyChain()})
	})
	mux.HandleFunc("/api/reset", func(w http.ResponseWriter, r *http.Request) {
		ledger = engine.NewLedger()
		writeJSON(w, 200, ledger.Snapshot())
	})

	post := func(path string, fn func(req) (*engine.Event, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				writeErr(w, 405, fmt.Errorf("POST only"))
				return
			}
			q, err := decode(r)
			if err != nil {
				writeErr(w, 400, err)
				return
			}
			ev, err := fn(q)
			if err != nil {
				writeErr(w, 400, err)
				return
			}
			writeJSON(w, 200, map[string]any{"event": ev, "state": ledger.Snapshot()})
		})
	}

	post("/api/fund-reserve", func(q req) (*engine.Event, error) {
		a, e := q.amt()
		if e != nil {
			return nil, e
		}
		return ledger.FundReserve(a)
	})
	post("/api/reserve", func(q req) (*engine.Event, error) {
		a, e := q.amt()
		if e != nil {
			return nil, e
		}
		return ledger.Reserve(q.Participant, a)
	})
	post("/api/cancel-reservation", func(q req) (*engine.Event, error) {
		a, e := q.amt()
		if e != nil {
			return nil, e
		}
		return ledger.CancelReservation(q.Participant, a)
	})
	post("/api/allocate-reserved", func(q req) (*engine.Event, error) {
		a, e := q.amt()
		if e != nil {
			return nil, e
		}
		return ledger.AllocateReservedToCell(q.Participant, q.Cell, a)
	})
	post("/api/allocate-recovered", func(q req) (*engine.Event, error) {
		a, e := q.amt()
		if e != nil {
			return nil, e
		}
		return ledger.AllocateFromRecovered(q.Cell, a)
	})
	post("/api/buyback", func(q req) (*engine.Event, error) {
		a, e := q.amt()
		if e != nil {
			return nil, e
		}
		return ledger.Buyback(q.Cell, a)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("MIHENK closed-supply app running on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
