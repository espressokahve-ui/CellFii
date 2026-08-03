// Cosmos SDK v0.50 wiring for the closedsupply module.
//
// This file is DELIVERY-ONLY: it imports the Cosmos SDK and therefore compiles
// inside an Ignite-scaffolded chain, not in a bare sandbox. The transition logic
// it calls (guard-then-move) is exactly the logic proven in ../types/pools_test.go.
//
// State is stored per-bucket with cosmossdk.io/collections (idiomatic v0.50) so it
// scales to many cells and participants. Amounts are math.Int (arbitrary precision).
package keeper

import (
	"context"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/store"
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mihenk/x/closedsupply/types"
)

// Pool key ids (match patent 1010–1040).
const (
	PoolReserve   int32 = 0
	PoolTreasury  int32 = 1
	PoolRecovered int32 = 2
	PoolMarketAcq int32 = 3
)

// TotalSupply as an on-chain integer (1e9 SOLO @ 6 dp). Set once at genesis.
var TotalSupply = math.NewInt(1_000_000_000_000_000)

type Keeper struct {
	Schema collections.Schema

	// SOLO buckets — these three ledgers together must always sum to TotalSupply.
	PoolBalances collections.Map[int32, math.Int]  // pool id      -> balance
	Reserved     collections.Map[string, math.Int] // participant  -> SOLO- (1070)
	Allocated    collections.Map[string, math.Int] // cellID       -> allocated (700)

	// Derived Solo+ ledger — NOT part of conservation.
	LocalRights collections.Map[string, math.Int] // cellID -> local rights

	authority string // gov/operator address allowed to run privileged msgs
}

func NewKeeper(sk store.KVStoreService, authority string) Keeper {
	sb := collections.NewSchemaBuilder(sk)
	k := Keeper{
		PoolBalances: collections.NewMap(sb, collections.NewPrefix(0), "pools", collections.Int32Key, sdk.IntValue),
		Reserved:     collections.NewMap(sb, collections.NewPrefix(1), "reserved", collections.StringKey, sdk.IntValue),
		Allocated:    collections.NewMap(sb, collections.NewPrefix(2), "allocated", collections.StringKey, sdk.IntValue),
		LocalRights:  collections.NewMap(sb, collections.NewPrefix(3), "localrights", collections.StringKey, sdk.IntValue),
		authority:    authority,
	}
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// InitGenesis mints the whole supply once, into Treasury. No other code path
// ever creates or destroys SOLO.
func (k Keeper) InitGenesis(ctx context.Context) error {
	return k.PoolBalances.Set(ctx, PoolTreasury, TotalSupply)
}

// ---- helpers ---------------------------------------------------------------

func (k Keeper) pool(ctx context.Context, id int32) math.Int {
	v, err := k.PoolBalances.Get(ctx, id)
	if err != nil {
		return math.ZeroInt()
	}
	return v
}

func (k Keeper) amt(ctx context.Context, m collections.Map[string, math.Int], key string) math.Int {
	v, err := m.Get(ctx, key)
	if err != nil {
		return math.ZeroInt()
	}
	return v
}

func setOrDelete(ctx context.Context, m collections.Map[string, math.Int], key string, v math.Int) error {
	if v.IsZero() {
		return m.Remove(ctx, key)
	}
	return m.Set(ctx, key, v)
}

// ---- one representative transition -----------------------------------------
// MsgReserve: Treasury -> reserved[participant]  (SOLO -> SOLO-).
// Every other transition (Allocate, Buyback, CancelReservation, ...) follows the
// identical guard-then-move shape — see ../types/pools.go for all six.

func (k Keeper) Reserve(ctx context.Context, participant string, amount math.Int) error {
	if !amount.IsPositive() {
		return types.ErrZero
	}
	tre := k.pool(ctx, PoolTreasury)
	if amount.GT(tre) {
		return types.ErrInsufficient // cannot reserve more than the free supply
	}
	if err := k.PoolBalances.Set(ctx, PoolTreasury, tre.Sub(amount)); err != nil {
		return err
	}
	return setOrDelete(ctx, k.Reserved, participant, k.amt(ctx, k.Reserved, participant).Add(amount))
}

// ---- the conservation invariant (the star) ---------------------------------

// SumAllBuckets walks the three SOLO ledgers. Sorted iteration keeps it
// deterministic across nodes.
func (k Keeper) SumAllBuckets(ctx context.Context) math.Int {
	total := math.ZeroInt()
	_ = k.PoolBalances.Walk(ctx, nil, func(_ int32, v math.Int) (bool, error) { total = total.Add(v); return false, nil })
	_ = k.Reserved.Walk(ctx, nil, func(_ string, v math.Int) (bool, error) { total = total.Add(v); return false, nil })
	_ = k.Allocated.Walk(ctx, nil, func(_ string, v math.Int) (bool, error) { total = total.Add(v); return false, nil })
	return total
}

// RegisterInvariants hooks conservation into the crisis module. If it ever
// returns broken=true, the chain HALTS — a machine-detectable proof that supply
// was violated (patent [0176]: nonzero violation rate is an observable indicator).
func RegisterInvariants(ir sdk.InvariantRegistry, k Keeper) {
	ir.RegisterRoute(types.ModuleName, "conservation-of-supply", ConservationInvariant(k))
}

func ConservationInvariant(k Keeper) sdk.Invariant {
	return func(ctx sdk.Context) (string, bool) {
		total := k.SumAllBuckets(ctx)
		broken := !total.Equal(TotalSupply)
		return sdk.FormatInvariant(types.ModuleName, "conservation-of-supply",
			fmt.Sprintf("total SOLO = %s, expected = %s", total, TotalSupply)), broken
	}
}
