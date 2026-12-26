package executor

import (
	"testing"
	"time"

	"github.com/caigee-cmd/cli2api/internal/accounts"
)

func expiringQuotaSnapshot(now time.Time) *accounts.QuotaSnapshot {
	return &accounts.QuotaSnapshot{
		Remaining: 100, Total: 100, FetchedAt: now.Format(time.RFC3339),
		Packages: []accounts.QuotaPackage{{
			Remain: 100, Scope: accounts.QuotaPackageScopeAccountFEFO,
			EndsAt: now.Add(24 * time.Hour).Unix(),
		}},
	}
}

func countAdaptivePicks(t *testing.T, p *Pool, q RouteQuery, picks int) map[string]int {
	t.Helper()
	counts := map[string]int{}
	for i := 0; i < picks; i++ {
		item, ok := p.PickRoute(q)
		if !ok {
			t.Fatal("adaptive route returned no candidate")
		}
		counts[item.ID]++
	}
	return counts
}

// The live pick path is core/route.SelectStateful, so the expiring-credit
// urgency (R28) must reach it. Two accounts with equal weight: without the
// boost the split is even, with it the expiring account must win clearly.
func TestLiveAdaptivePickAppliesExpiringCreditBoost(t *testing.T) {
	now := time.Now().UTC()
	ready := boolPtr(true)
	p := NewPool(nil, nil)
	p.SetRoutingStrategy(RoutingStrategyAdaptive)
	p.Upsert(Item{ID: "plain", Provider: "workbuddy", Ready: ready, Weight: 1, Models: []string{"paid"}})
	p.Upsert(Item{ID: "expiring", Provider: "workbuddy", Ready: ready, Weight: 1, Models: []string{"paid"}, Quota: expiringQuotaSnapshot(now)})

	const picks = 2000
	counts := countAdaptivePicks(t, p, RouteQuery{PublicModel: "paid", ProviderFilter: "workbuddy"}, picks)
	if counts["expiring"] < picks*70/100 {
		t.Fatalf("expiring-credit account picked %d of %d (plain=%d): the live adaptive path must apply the quota boost",
			counts["expiring"], picks, counts["plain"])
	}
}

// A stale snapshot must not bias the live pick.
func TestLiveAdaptivePickIgnoresStaleQuota(t *testing.T) {
	now := time.Now().UTC()
	ready := boolPtr(true)
	stale := expiringQuotaSnapshot(now)
	stale.FetchedAt = now.Add(-2 * adaptiveQuotaFreshness).Format(time.RFC3339)

	p := NewPool(nil, nil)
	p.SetRoutingStrategy(RoutingStrategyAdaptive)
	p.Upsert(Item{ID: "plain", Provider: "workbuddy", Ready: ready, Weight: 1, Models: []string{"paid"}})
	p.Upsert(Item{ID: "stale", Provider: "workbuddy", Ready: ready, Weight: 1, Models: []string{"paid"}, Quota: stale})

	const picks = 2000
	counts := countAdaptivePicks(t, p, RouteQuery{PublicModel: "paid", ProviderFilter: "workbuddy"}, picks)
	if counts["stale"] > picks*65/100 {
		t.Fatalf("stale-quota account picked %d of %d (plain=%d): stale data must not boost",
			counts["stale"], picks, counts["plain"])
	}
}

// Free models spend no credits, so they must not create urgency on the live
// path either.
func TestLiveAdaptivePickIgnoresFreeModelQuota(t *testing.T) {
	now := time.Now().UTC()
	ready := boolPtr(true)
	p := NewPool(nil, nil)
	p.SetRoutingStrategy(RoutingStrategyAdaptive)
	p.Upsert(Item{ID: "plain", Provider: "workbuddy", Ready: ready, Weight: 1, Models: []string{"paid"}})
	p.Upsert(Item{
		ID: "free", Provider: "workbuddy", Ready: ready, Weight: 1, Models: []string{"paid"},
		FreeModels: []string{"paid"}, Quota: expiringQuotaSnapshot(now),
	})

	const picks = 2000
	counts := countAdaptivePicks(t, p, RouteQuery{PublicModel: "paid", ProviderFilter: "workbuddy"}, picks)
	if counts["free"] > picks*65/100 {
		t.Fatalf("free-model account picked %d of %d (plain=%d): free models must not boost",
			counts["free"], picks, counts["plain"])
	}
}
