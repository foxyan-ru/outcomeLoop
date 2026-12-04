package router

import "testing"

func TestBanditPrefersLowerCostPerSuccess(t *testing.T) {
	b := NewBandit()
	b.Epsilon = 0
	routes := []Route{{ID: "cheap"}, {ID: "pricey"}}
	for i := 0; i < 100; i++ {
		b.Update("w", "cheap", i%2 == 0, 0.003)  // 50% success
		b.Update("w", "pricey", i%10 != 0, 0.01) // 90% success
	}
	// cheap: 0.003/0.5 = 0.006 per success; pricey: 0.01/0.9 = 0.011 -> cheap wins
	if got := b.Choose("w", routes, 0, func(Route) float64 { return 0 }); got.ID != "cheap" {
		t.Fatalf("expected cheap, got %s", got.ID)
	}
}
