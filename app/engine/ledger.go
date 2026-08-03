package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Event is one applied state transition, cryptographically linked to the previous
// one. This is the running reference implementation of the patent's Event Registry
// (1210) + cryptographic linking (claim 83): tampering with any past event breaks
// every subsequent hash.
type Event struct {
	Index    uint64         `json:"index"`
	Time     string         `json:"time"`
	Op       string         `json:"op"`
	Args     map[string]any `json:"args"`
	PrevHash string         `json:"prevHash"`
	Hash     string         `json:"hash"`
}

// Ledger is the running node: one global book, guarded by a mutex so writes are
// serialized (the on-chain analogue is block-sequential execution), plus the
// hash-chained event log.
type Ledger struct {
	mu     sync.RWMutex
	book   *PoolBook
	events []Event
}

func NewLedger() *Ledger { return &Ledger{book: NewGenesisBook()} }

func eventDigest(prev string, index uint64, t, op string, args map[string]any) string {
	// map marshaling is key-sorted in Go, hence deterministic across nodes.
	payload, _ := json.Marshal(map[string]any{
		"index": index, "time": t, "op": op, "args": args, "prev": prev,
	})
	sum := sha256.Sum256(append([]byte(prev), payload...))
	return hex.EncodeToString(sum[:])
}

// EventDigest is the exported form used by alternative stores (e.g. Postgres) so
// every backend produces the identical hash chain for the same events.
func EventDigest(prev string, index uint64, t, op string, args map[string]any) string {
	return eventDigest(prev, index, t, op, args)
}

func (l *Ledger) lastHashLocked() string {
	if len(l.events) == 0 {
		return "GENESIS"
	}
	return l.events[len(l.events)-1].Hash
}

// apply runs a mutating op under lock, verifies conservation, then appends a
// hash-chained event. A failed op records nothing; a broken invariant is refused
// and surfaced (never happens for a correct transition set).
func (l *Ledger) apply(op string, args map[string]any, fn func() error) (*Event, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := fn(); err != nil {
		return nil, err
	}
	if err := l.book.CheckInvariant(); err != nil {
		return nil, fmt.Errorf("INVARIANT HALT: %w", err)
	}

	prev := l.lastHashLocked()
	e := Event{
		Index:    uint64(len(l.events)),
		Time:     time.Now().UTC().Format(time.RFC3339Nano),
		Op:       op,
		Args:     args,
		PrevHash: prev,
	}
	e.Hash = eventDigest(prev, e.Index, e.Time, e.Op, e.Args)
	l.events = append(l.events, e)
	return &e, nil
}

// ---- public transitions (thin wrappers over the proven core) ---------------

func (l *Ledger) FundReserve(amt Amount) (*Event, error) {
	return l.apply("fund-reserve", map[string]any{"amount": amt}, func() error { return l.book.FundReserve(amt) })
}
func (l *Ledger) Reserve(p string, amt Amount) (*Event, error) {
	return l.apply("reserve", map[string]any{"participant": p, "amount": amt}, func() error { return l.book.Reserve(p, amt) })
}
func (l *Ledger) CancelReservation(p string, amt Amount) (*Event, error) {
	return l.apply("cancel-reservation", map[string]any{"participant": p, "amount": amt}, func() error { return l.book.CancelReservation(p, amt) })
}
func (l *Ledger) AllocateReservedToCell(p, cell string, amt Amount) (*Event, error) {
	return l.apply("allocate-reserved", map[string]any{"participant": p, "cell": cell, "amount": amt}, func() error { return l.book.AllocateReservedToCell(p, cell, amt) })
}
func (l *Ledger) AllocateFromRecovered(cell string, amt Amount) (*Event, error) {
	return l.apply("allocate-recovered", map[string]any{"cell": cell, "amount": amt}, func() error { return l.book.AllocateFromRecovered(cell, amt) })
}
func (l *Ledger) Buyback(cell string, amt Amount) (*Event, error) {
	return l.apply("buyback", map[string]any{"cell": cell, "amount": amt}, func() error { return l.book.Buyback(cell, amt) })
}

// ---- read side -------------------------------------------------------------

type Snapshot struct {
	TotalSupply Amount            `json:"totalSupply"`
	Total       Amount            `json:"total"`
	InvariantOK bool              `json:"invariantOk"`
	Pools       map[string]Amount `json:"pools"`
	Reserved    map[string]Amount `json:"reserved"`
	Allocated   map[string]Amount `json:"allocated"`
	LocalRights map[string]Amount `json:"localRights"`
	EventCount  int               `json:"eventCount"`
	ChainOK     bool              `json:"chainOk"`
}

func (l *Ledger) Snapshot() Snapshot {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return Snapshot{
		TotalSupply: TotalSupply,
		Total:       l.book.Total(),
		InvariantOK: l.book.CheckInvariant() == nil,
		Pools:       l.book.Pools(),
		Reserved:    l.book.ReservedAll(),
		Allocated:   l.book.AllocatedAll(),
		LocalRights: l.book.LocalRightsAll(),
		EventCount:  len(l.events),
		ChainOK:     l.verifyLocked(),
	}
}

func (l *Ledger) Events() []Event {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Event, len(l.events))
	copy(out, l.events)
	return out
}

// VerifyChain re-derives every hash from GENESIS and checks the links — proof the
// event log has not been altered.
func (l *Ledger) VerifyChain() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.verifyLocked()
}

func (l *Ledger) verifyLocked() bool {
	prev := "GENESIS"
	for _, e := range l.events {
		if e.PrevHash != prev {
			return false
		}
		if eventDigest(prev, e.Index, e.Time, e.Op, e.Args) != e.Hash {
			return false
		}
		prev = e.Hash
	}
	return true
}
