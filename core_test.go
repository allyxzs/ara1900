package main

import "testing"

func TestDemoThreeCookable(t *testing.T) {
	res, err := Match(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if res.Cookable != 3 || len(res.Recipes) != 5 {
		t.Fatalf("cookable=%d recipes=%d", res.Cookable, len(res.Recipes))
	}
	if res.Recipes[0].CoveragePct != 100 || !res.Recipes[0].Cookable {
		t.Fatalf("best = %+v", res.Recipes[0])
	}
	if res.BasketCost != 68.0 {
		t.Fatalf("basket cost = %.2f", res.BasketCost)
	}
	// moqueca misses peixe and leite de coco entirely: coverage (0+1+0+1)/4
	for _, r := range res.Recipes {
		if r.Name == "Moqueca de peixe" && r.CoveragePct != 50 {
			t.Fatalf("moqueca coverage = %.1f", r.CoveragePct)
		}
	}
}

func TestUnitConversionAndPricing(t *testing.T) {
	res, err := Match(MatchRequest{
		Basket:  []BasketItem{{"arroz", 1, "kg", 10}, {"ovos", 1, "dz", 12}},
		Recipes: []Recipe{{"Arroz com ovo", 20, 2, []Ingredient{{"arroz", 250, "g"}, {"ovos", 2, "un"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := res.Recipes[0]
	if !r.Cookable || r.CoveragePct != 100 {
		t.Fatalf("score = %+v", r)
	}
	// 250g of 10/kg = 2.50; 2 eggs of 12/dozen = 2.00
	if r.UsedCost != 4.5 {
		t.Fatalf("used cost = %.2f", r.UsedCost)
	}
}

func TestPartialAndErrors(t *testing.T) {
	res, err := Match(MatchRequest{
		Basket:  []BasketItem{{"leite", 500, "ml", 3}},
		Recipes: []Recipe{{"Vitamina", 5, 1, []Ingredient{{"leite", 1, "l"}, {"banana", 2, "un"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Recipes[0].CoveragePct != 25 || len(res.Recipes[0].Missing) != 2 {
		t.Fatalf("partial = %+v", res.Recipes[0])
	}
	if _, err := Match(MatchRequest{}); err == nil {
		t.Fatal("empty request should fail")
	}
	bad := DemoRequest()
	bad.Basket[0].Unit = "saco"
	if _, err := Match(bad); err == nil {
		t.Fatal("unknown unit should fail")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	res, _ := Match(DemoRequest())
	if GraficoSVG(res) != GraficoSVG(res) {
		t.Fatal("grafico not deterministic")
	}
}
