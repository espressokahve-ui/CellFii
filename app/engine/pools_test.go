package engine

import (
	"math/rand"
	"testing"
)

func TestGenesisConservation(t *testing.T) {
	b := NewGenesisBook()
	if got := b.Total(); got != TotalSupply {
		t.Fatalf("genesis total = %d, want %d", got, TotalSupply)
	}
	if err := b.CheckInvariant(); err != nil {
		t.Fatal(err)
	}
	if b.PoolBalance(Treasury) != TotalSupply {
		t.Fatal("expected all supply in Treasury at genesis")
	}
}

func TestFullCyclePreservesSupply(t *testing.T) {
	b := NewGenesisBook()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	inv := func() {
		if err := b.CheckInvariant(); err != nil {
			t.Fatal(err)
		}
	}

	must(b.FundReserve(50_000_000))                            ; inv()
	must(b.Reserve("alice", 1_000_000))                        ; inv()
	must(b.Reserve("bob", 2_000_000))                          ; inv()
	must(b.AllocateReservedToCell("alice", "MCC-1", 1_000_000)); inv()
	must(b.CancelReservation("bob", 2_000_000))                ; inv() // unmatched -> global
	must(b.Buyback("MCC-1", 400_000))                          ; inv() // exit -> Recovered
	must(b.AllocateFromRecovered("MCC-2", 400_000))            ; inv() // reuse, no mint

	if b.Allocated("MCC-1") != 600_000 {
		t.Fatalf("MCC-1 allocated = %d, want 600000", b.Allocated("MCC-1"))
	}
	if b.Allocated("MCC-2") != 400_000 {
		t.Fatalf("MCC-2 allocated = %d, want 400000", b.Allocated("MCC-2"))
	}
	// derived Solo+ tracks the allocation 1:1 but is not part of the supply
	if b.LocalRights("MCC-1") != b.Allocated("MCC-1") {
		t.Fatal("Solo+ derivation drifted from allocation")
	}
	if b.Total() != TotalSupply {
		t.Fatal("supply drifted after full cycle")
	}
}

func TestRejectsOverspendWithoutSideEffects(t *testing.T) {
	b := NewGenesisBook()

	if err := b.Reserve("mallory", TotalSupply+1); err == nil {
		t.Fatal("expected insufficient error reserving more than supply")
	}
	if b.Total() != TotalSupply {
		t.Fatal("a rejected op must not change supply")
	}

	_ = b.Reserve("mallory", 10)
	if err := b.AllocateReservedToCell("mallory", "MCC-1", 11); err == nil {
		t.Fatal("expected insufficient error allocating more than reserved")
	}
	if b.Reserved("mallory") != 10 {
		t.Fatal("a rejected allocation must leave the reservation intact")
	}
	if b.Total() != TotalSupply {
		t.Fatal("a rejected op must not change supply")
	}
}

// TestConservationUnderFuzzedSequences is the Cosmos analogue of a Foundry
// invariant test: throw thousands of random VALID and INVALID operations at the
// book. Whether each op commits or is rejected, conservation must never break —
// this is the property the SDK crisis module enforces on-chain every block.
func TestConservationUnderFuzzedSequences(t *testing.T) {
	b := NewGenesisBook()
	r := rand.New(rand.NewSource(1))
	parts := []string{"p0", "p1", "p2", "p3"}
	cells := []string{"c0", "c1", "c2"}
	pick := func(s []string) string { return s[r.Intn(len(s))] }

	const iters = 200_000
	for i := 0; i < iters; i++ {
		amt := Amount(r.Int63n(5_000_000)) // deliberately may exceed a bucket
		switch r.Intn(6) {
		case 0:
			_ = b.FundReserve(amt)
		case 1:
			_ = b.Reserve(pick(parts), amt)
		case 2:
			_ = b.CancelReservation(pick(parts), amt)
		case 3:
			_ = b.AllocateReservedToCell(pick(parts), pick(cells), amt)
		case 4:
			_ = b.AllocateFromRecovered(pick(cells), amt)
		case 5:
			_ = b.Buyback(pick(cells), amt)
		}
		if b.Total() != TotalSupply {
			t.Fatalf("iter %d: CONSERVATION BROKEN, total=%d", i, b.Total())
		}
	}
	if err := b.CheckInvariant(); err != nil {
		t.Fatal(err)
	}
}
