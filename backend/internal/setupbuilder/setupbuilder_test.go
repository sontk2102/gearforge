package setupbuilder

import "testing"

func candidates() []Candidate {
	return []Candidate{
		{ProductID: 1, VariantID: 1, Name: "Mouse FPS", CategorySlug: "chuot", CategoryName: "Chuột", Price: 800000, Available: 10, Rating: 4.8, SearchText: "chuot fps nhe"},
		{ProductID: 2, VariantID: 2, Name: "Mouse Cheap", CategorySlug: "chuot", CategoryName: "Chuột", Price: 300000, Available: 10, Rating: 4.0, SearchText: "chuot"},
		{ProductID: 3, VariantID: 3, Name: "KB Pro", CategorySlug: "ban-phim", CategoryName: "Bàn phím", Price: 1500000, Available: 5, Rating: 4.7, SearchText: "phim fps"},
		{ProductID: 4, VariantID: 4, Name: "Headset", CategorySlug: "tai-nghe", CategoryName: "Tai nghe", Price: 1000000, Available: 5, Rating: 4.5, SearchText: "tai nghe fps"},
		{ProductID: 5, VariantID: 5, Name: "Pad", CategorySlug: "lot-chuot", CategoryName: "Lót chuột", Price: 300000, Available: 20, Rating: 4.6, SearchText: "lot chuot"},
	}
}

func TestRecommendWithinBudgetAndOwned(t *testing.T) {
	res := Recommend(Input{Game: "FPS", Budget: 5000000, OwnedCategories: []string{"lot-chuot"}}, candidates())
	if len(res.Picks) != 3 {
		t.Fatalf("expected 3 picks (owned skipped), got %d", len(res.Picks))
	}
	if res.Total <= 0 || res.OverBudget {
		t.Fatalf("total %d over %v", res.Total, res.OverBudget)
	}
	for _, p := range res.Picks {
		if p.Reason == "" {
			t.Error("pick must have reason")
		}
	}
}

func TestRecommendOverBudgetHints(t *testing.T) {
	res := Recommend(Input{Game: "FPS", Budget: 1000000}, candidates())
	if !res.OverBudget || res.OverBy <= 0 {
		t.Fatalf("expected over budget: %+v", res)
	}
	if len(res.DowngradeHints) == 0 {
		t.Fatal("expected downgrade hints")
	}
}
