package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Receituário Vivo · Feiras e Mercados: ranks recipes by how much of each
// one the market basket already covers, with unit conversion and pro-rata
// ingredient pricing from the basket itself.

type BasketItem struct {
	Item  string  `json:"item"`
	Qty   float64 `json:"qty"`
	Unit  string  `json:"unit"`
	Price float64 `json:"price"`
}

type Ingredient struct {
	Item string  `json:"item"`
	Qty  float64 `json:"qty"`
	Unit string  `json:"unit"`
}

type Recipe struct {
	Name        string       `json:"name"`
	Minutes     int          `json:"minutes"`
	Servings    int          `json:"servings"`
	Ingredients []Ingredient `json:"ingredients"`
}

type MatchRequest struct {
	Basket  []BasketItem `json:"basket"`
	Recipes []Recipe     `json:"recipes"`
}

type Missing struct {
	Item string  `json:"item"`
	Need float64 `json:"need"`
	Have float64 `json:"have"`
	Unit string  `json:"unit"`
}

type RecipeScore struct {
	Name        string    `json:"name"`
	Minutes     int       `json:"minutes"`
	Servings    int       `json:"servings"`
	CoveragePct float64   `json:"coverage_pct"`
	Score       float64   `json:"score"`
	UsedCost    float64   `json:"used_cost"`
	Cookable    bool      `json:"cookable"`
	Missing     []Missing `json:"missing"`
}

type MatchResult struct {
	Recipes    []RecipeScore `json:"recipes"`
	Cookable   int           `json:"cookable"`
	BasketItems int          `json:"basket_items"`
	BasketCost float64       `json:"basket_cost"`
	Best       string        `json:"best"`
}

// unitInfo returns (family, factor to base unit g / ml / un).
func unitInfo(unit string) (string, float64, error) {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "g":
		return "mass", 1, nil
	case "kg":
		return "mass", 1000, nil
	case "ml":
		return "volume", 1, nil
	case "l":
		return "volume", 1000, nil
	case "un", "unit", "pc":
		return "count", 1, nil
	case "dz", "dozen":
		return "count", 12, nil
	}
	return "", 0, fmt.Errorf("unknown unit %q (use g, kg, ml, l, un, dz)", unit)
}

func baseUnit(family string) string {
	switch family {
	case "mass":
		return "g"
	case "volume":
		return "ml"
	}
	return "un"
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Match(req MatchRequest) (MatchResult, error) {
	if len(req.Basket) == 0 {
		return MatchResult{}, fmt.Errorf("basket is empty")
	}
	if len(req.Recipes) == 0 {
		return MatchResult{}, fmt.Errorf("no recipes given")
	}
	type stock struct {
		family      string
		baseQty     float64
		pricePerBase float64
	}
	have := map[string]stock{}
	basketCost := 0.0
	for _, b := range req.Basket {
		if strings.TrimSpace(b.Item) == "" || b.Qty <= 0 || b.Price < 0 {
			return MatchResult{}, fmt.Errorf("invalid basket item %+v", b)
		}
		fam, factor, err := unitInfo(b.Unit)
		if err != nil {
			return MatchResult{}, err
		}
		key := strings.ToLower(strings.TrimSpace(b.Item))
		base := b.Qty * factor
		s := have[key]
		if s.family != "" && s.family != fam {
			return MatchResult{}, fmt.Errorf("item %s mixes unit families", b.Item)
		}
		// weighted average price per base unit when an item repeats
		total := s.baseQty + base
		s.pricePerBase = (s.pricePerBase*s.baseQty + b.Price) / total
		s.family, s.baseQty = fam, total
		have[key] = s
		basketCost += b.Price
	}
	res := MatchResult{BasketItems: len(req.Basket), BasketCost: round2(basketCost)}
	for _, r := range req.Recipes {
		if strings.TrimSpace(r.Name) == "" || len(r.Ingredients) == 0 || r.Minutes < 0 {
			return MatchResult{}, fmt.Errorf("invalid recipe %q", r.Name)
		}
		sc := RecipeScore{Name: r.Name, Minutes: r.Minutes, Servings: r.Servings, Missing: []Missing{}}
		ratioSum, used := 0.0, 0.0
		for _, ing := range r.Ingredients {
			if ing.Qty <= 0 {
				return MatchResult{}, fmt.Errorf("recipe %s: ingredient %s needs qty > 0", r.Name, ing.Item)
			}
			fam, factor, err := unitInfo(ing.Unit)
			if err != nil {
				return MatchResult{}, err
			}
			need := ing.Qty * factor
			s, ok := have[strings.ToLower(strings.TrimSpace(ing.Item))]
			got := 0.0
			if ok && s.family == fam {
				got = math.Min(s.baseQty, need)
				used += got * s.pricePerBase
			}
			ratioSum += got / need
			if got < need {
				sc.Missing = append(sc.Missing, Missing{
					Item: ing.Item, Need: round1(need), Have: round1(got), Unit: baseUnit(fam)})
			}
		}
		sc.CoveragePct = round1(ratioSum / float64(len(r.Ingredients)) * 100)
		sc.UsedCost = round2(used)
		sc.Cookable = len(sc.Missing) == 0
		sc.Score = round1(sc.CoveragePct - 4*float64(len(sc.Missing)) - 0.1*float64(r.Minutes))
		if sc.Cookable {
			res.Cookable++
		}
		res.Recipes = append(res.Recipes, sc)
	}
	sort.SliceStable(res.Recipes, func(i, j int) bool {
		if res.Recipes[i].Score != res.Recipes[j].Score {
			return res.Recipes[i].Score > res.Recipes[j].Score
		}
		return res.Recipes[i].Minutes < res.Recipes[j].Minutes
	})
	res.Best = res.Recipes[0].Name
	return res, nil
}

func DemoRequest() MatchRequest {
	return MatchRequest{
		Basket: []BasketItem{
			{"tomate", 1, "kg", 8}, {"cebola", 500, "g", 3}, {"ovos", 1, "dz", 9},
			{"queijo minas", 400, "g", 16}, {"couve", 2, "un", 5}, {"mandioca", 1.5, "kg", 7.5},
			{"feijao fradinho", 500, "g", 6}, {"limao", 6, "un", 3},
			{"farinha de mandioca", 500, "g", 5.5}, {"leite", 1, "l", 5},
		},
		Recipes: []Recipe{
			{"Omelete da feira", 15, 2, []Ingredient{{"ovos", 4, "un"}, {"tomate", 200, "g"}, {"cebola", 100, "g"}, {"queijo minas", 80, "g"}}},
			{"Caldo de mandioca com couve", 40, 4, []Ingredient{{"mandioca", 800, "g"}, {"couve", 1, "un"}, {"cebola", 150, "g"}, {"leite", 300, "ml"}}},
			{"Feijao fradinho com couve e farofa", 35, 4, []Ingredient{{"feijao fradinho", 400, "g"}, {"couve", 1, "un"}, {"farinha de mandioca", 150, "g"}, {"limao", 1, "un"}}},
			{"Moqueca de peixe", 45, 4, []Ingredient{{"peixe", 800, "g"}, {"tomate", 400, "g"}, {"leite de coco", 400, "ml"}, {"limao", 2, "un"}}},
			{"Bolo de fuba com queijo", 50, 8, []Ingredient{{"fuba", 300, "g"}, {"ovos", 3, "un"}, {"leite", 400, "ml"}, {"queijo minas", 100, "g"}, {"acucar", 200, "g"}}},
		},
	}
}
