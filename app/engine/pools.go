// Package engine is the pure, dependency-free core of the Closed Supply
// Allocation Engine (patent module 1000). Identical logic to the Cosmos module's
// types package; here it powers a runnable reference application. No method mints
// or burns — every transition only MOVES SOLO between buckets, so the global
// supply is conserved (Invariant 1).
package engine

import "errors"

type Amount = uint64

// Fixed global supply: 1,000,000,000 SOLO @ 6 dp. Created once, never changed.
const TotalSupply Amount = 1_000_000_000_000_000

type Pool int

const (
	Reserve   Pool = iota // 1010 system reserve
	Treasury              // 1020 free/uncommitted global supply
	Recovered             // 1030 exited entitlements, ready to re-allocate
	MarketAcq             // 1040 supply repurchased from the market
	poolCount
)

var (
	ErrInsufficient = errors.New("insufficient balance in source bucket")
	ErrZero         = errors.New("amount must be positive")
)

// PoolBook is the single global SOLO record. Cells and reservations hold only
// derived allocations. Invariant: Σpools + Σreserved + Σallocated == TotalSupply.
type PoolBook struct {
	pools       [poolCount]Amount
	reserved    map[string]Amount // participant -> SOLO- (1070)
	allocated   map[string]Amount // cellID      -> allocated to MCC (700)
	localRights map[string]Amount // cellID      -> derived Solo+ (NOT part of supply)
}

func NewGenesisBook() *PoolBook {
	b := &PoolBook{
		reserved:    map[string]Amount{},
		allocated:   map[string]Amount{},
		localRights: map[string]Amount{},
	}
	b.pools[Treasury] = TotalSupply
	return b
}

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

func (b *PoolBook) CheckInvariant() error {
	if b.Total() != TotalSupply {
		return errors.New("CONSERVATION VIOLATED")
	}
	return nil
}

func mapAdd(m map[string]Amount, k string, amt Amount) { m[k] += amt }
func mapSub(m map[string]Amount, k string, amt Amount) {
	m[k] -= amt
	if m[k] == 0 {
		delete(m, k)
	}
}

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

func (b *PoolBook) AllocateReservedToCell(participant, cell string, amt Amount) error {
	if amt == 0 {
		return ErrZero
	}
	if amt > b.reserved[participant] {
		return ErrInsufficient
	}
	mapSub(b.reserved, participant, amt)
	mapAdd(b.allocated, cell, amt)
	mapAdd(b.localRights, cell, amt) // derived; not part of conservation
	return nil
}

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

// ---- read-only accessors ---------------------------------------------------

func (b *PoolBook) PoolBalance(p Pool) Amount          { return b.pools[p] }
func (b *PoolBook) Reserved(participant string) Amount { return b.reserved[participant] }
func (b *PoolBook) Allocated(cell string) Amount       { return b.allocated[cell] }
func (b *PoolBook) LocalRights(cell string) Amount     { return b.localRights[cell] }

func (b *PoolBook) Pools() map[string]Amount {
	return map[string]Amount{
		"reserve":   b.pools[Reserve],
		"treasury":  b.pools[Treasury],
		"recovered": b.pools[Recovered],
		"marketAcq": b.pools[MarketAcq],
	}
}
func (b *PoolBook) ReservedAll() map[string]Amount    { return copyMap(b.reserved) }
func (b *PoolBook) AllocatedAll() map[string]Amount   { return copyMap(b.allocated) }
func (b *PoolBook) LocalRightsAll() map[string]Amount { return copyMap(b.localRights) }

func copyMap(m map[string]Amount) map[string]Amount {
	out := make(map[string]Amount, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
