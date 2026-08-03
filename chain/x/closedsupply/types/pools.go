// Package types contains the pure, consensus-safe core of the Closed Supply
// Allocation Engine (patent module 1000). It has NO external dependencies, so it
// can be unit-tested in isolation and reused UNCHANGED inside the Cosmos SDK
// keeper. In production, replace the uint64 Amount with cosmossdk.io/math.Int
// (arbitrary precision) — every operation below is a pure balance MOVE, so the
// swap is mechanical.
package types

import "errors"

// Amount is a SOLO quantity in integer base units.
// 1e9 SOLO * 1e6 decimals = 1e15, comfortably inside uint64 (< ~1.8e19).
type Amount = uint64

// TotalSupply is the fixed global supply. It is created exactly once, at genesis,
// inside the PoolBook and is NEVER increased or decreased thereafter (Invariant 1).
// There is deliberately no Mint / Burn method anywhere in this package.
const TotalSupply Amount = 1_000_000_000_000_000 // 1,000,000,000 SOLO @ 6 dp

// Pool enumerates the four global reserve pools of the engine (patent 1010–1040).
type Pool int

const (
	Reserve   Pool = iota // 1010 — system reserve
	Treasury              // 1020 — uncommitted/free global supply (allocation source)
	Recovered             // 1030 — entitlements returned on exit, ready to re-allocate
	MarketAcq             // 1040 — supply repurchased from the market (buyback)
	poolCount
)

var (
	ErrInsufficient = errors.New("closedsupply: insufficient balance in source bucket")
	ErrOverflow     = errors.New("closedsupply: amount overflow")
	ErrZero         = errors.New("closedsupply: amount must be positive")
)

// PoolBook is the SINGLE global SOLO record. Per the patent, the global
// entitlement does not "live" inside any cell; capital cells and participant
// reservations hold only DERIVED allocations of this one record.
//
// Conservation invariant (Invariant 1) — must hold before and after every method
// and is re-checked every N blocks by the SDK crisis module:
//
//	Σ pools + Σ reserved + Σ allocated  ==  TotalSupply
//
// No method mints or burns. Every method only MOVES Amount between buckets.
type PoolBook struct {
	pools     [poolCount]Amount
	reserved  map[string]Amount // participant -> reserved acquisition state (SOLO-, 1070)
	allocated map[string]Amount // cellID      -> SOLO allocated to that MCC (700)

	// localRights is the DERIVED Solo+ ledger (local participation rights). It is
	// NOT part of SOLO conservation — its size can never change the total supply
	// (Invariant 2 / patent [0069], [0171]). Tracked only to show the derivation.
	localRights map[string]Amount // cellID -> local participation rights outstanding
}

// NewGenesisBook creates the entire supply once, into Treasury.
func NewGenesisBook() *PoolBook {
	b := &PoolBook{
		reserved:    map[string]Amount{},
		allocated:   map[string]Amount{},
		localRights: map[string]Amount{},
	}
	b.pools[Treasury] = TotalSupply
	return b
}

// ---- read side -------------------------------------------------------------

func (b *PoolBook) PoolBalance(p Pool) Amount      { return b.pools[p] }
func (b *PoolBook) Reserved(participant string) Amount { return b.reserved[participant] }
func (b *PoolBook) Allocated(cell string) Amount   { return b.allocated[cell] }
func (b *PoolBook) LocalRights(cell string) Amount { return b.localRights[cell] }

// Total sums every SOLO bucket. Addition is order-independent, hence deterministic.
func (b *PoolBook) Total() Amount {
	var t Amount
	for _, p := range b.pools {
		t += p
	}
	for _, v := range b.reserved {
		t += v
	}
	for _, v := range b.allocated {
		t += v
	}
	return t
}

// CheckInvariant is wired into the SDK invariant registry. Returns non-nil iff
// conservation is broken — which halts the chain via the crisis module. A nonzero
// violation is thus a machine-detectable event, exactly as the patent specifies.
func (b *PoolBook) CheckInvariant() error {
	if b.Total() != TotalSupply {
		return errors.New("closedsupply: CONSERVATION VIOLATED")
	}
	return nil
}

// ---- guarded helpers -------------------------------------------------------

func mapAdd(m map[string]Amount, k string, amt Amount) {
	m[k] += amt
}

func mapSub(m map[string]Amount, k string, amt Amount) {
	m[k] -= amt
	if m[k] == 0 {
		delete(m, k)
	}
}

// ---- state transitions (each preserves the invariant) ----------------------
// Pattern in every method: reject zero, validate the SOURCE has enough, THEN
// apply. Because every op is a matched pair of moves within a bounded total,
// the destination side can never overflow, and a rejected op mutates nothing.

// FundReserve moves free supply into the system reserve (Treasury -> Reserve).
func (b *PoolBook) FundReserve(amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.pools[Treasury] {
		return ErrInsufficient
	}
	b.pools[Treasury] -= amt
	b.pools[Reserve] += amt
	return nil
}

// Reserve sets aside global SOLO for a participant's purchase intent:
// Treasury -> reserved[participant]  (SOLO -> SOLO-, patent 1070 / MsgReserve).
func (b *PoolBook) Reserve(participant string, amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.pools[Treasury] {
		return ErrInsufficient
	}
	b.pools[Treasury] -= amt
	mapAdd(b.reserved, participant, amt)
	return nil
}

// CancelReservation returns an unmatched reservation to the global record:
// reserved[participant] -> Treasury.
func (b *PoolBook) CancelReservation(participant string, amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.reserved[participant] {
		return ErrInsufficient
	}
	mapSub(b.reserved, participant, amt)
	b.pools[Treasury] += amt
	return nil
}

// AllocateReservedToCell converts a MATCHED reservation into a cell allocation and
// issues the derived local participation right (Solo+):
// reserved[participant] -> allocated[cell];  localRights[cell] += amt.
// (Primary-market match — patent FIG 24 / MsgAllocate.)
func (b *PoolBook) AllocateReservedToCell(participant, cell string, amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.reserved[participant] {
		return ErrInsufficient
	}
	mapSub(b.reserved, participant, amt)
	mapAdd(b.allocated, cell, amt)
	mapAdd(b.localRights, cell, amt) // derived; NOT part of conservation
	return nil
}

// AllocateFromRecovered re-uses exited supply WITHOUT minting:
// Recovered -> allocated[cell];  localRights[cell] += amt.
func (b *PoolBook) AllocateFromRecovered(cell string, amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.pools[Recovered] {
		return ErrInsufficient
	}
	b.pools[Recovered] -= amt
	mapAdd(b.allocated, cell, amt)
	mapAdd(b.localRights, cell, amt)
	return nil
}

// Buyback exits a participant from a cell: the allocation returns to the Recovered
// pool and the derived local right is retired:
// allocated[cell] -> Recovered;  localRights[cell] -= amt.  (Buyback Engine 1060.)
func (b *PoolBook) Buyback(cell string, amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.allocated[cell] {
		return ErrInsufficient
	}
	mapSub(b.allocated, cell, amt)
	mapSub(b.localRights, cell, amt)
	b.pools[Recovered] += amt
	return nil
}
