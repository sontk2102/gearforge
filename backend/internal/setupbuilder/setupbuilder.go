// Package setupbuilder recommends a gear combo per category within budget.
package setupbuilder

import (
	"fmt"
	"sort"
	"strings"

	"gearforge/backend/internal/catalog"
)

type Input struct {
	Game            string   `json:"game"`
	Platform        string   `json:"platform"`
	Budget          int64    `json:"budget"`
	Priorities      []string `json:"priorities"`
	OwnedCategories []string `json:"owned_categories"`
	Style           string   `json:"style"`
}

type Candidate struct {
	ProductID    int64
	VariantID    int64
	Slug         string
	Name         string
	Brand        string
	CategorySlug string
	CategoryName string
	ImageURL     string
	Price        int64
	Available    int
	Rating       float64
	SearchText   string
	SuitableFor  string
}

type Pick struct {
	CategorySlug string
	CategoryName string
	Item         Candidate
	Reason       string
	Alternatives []Candidate
}

type Result struct {
	Picks          []Pick
	Total          int64
	Budget         int64
	Remaining      int64
	OverBudget     bool
	OverBy         int64
	DowngradeHints []string
	SkippedOwned   []string
}

// base allocation shares of budget per category
var shares = map[string]float64{
	"chuot": 0.16, "ban-phim": 0.26, "tai-nghe": 0.20,
	"man-hinh": 0.42, "ghe": 0.34, "lot-chuot": 0.05,
}

func wantedCategories(in Input) []string {
	cats := []string{"chuot", "ban-phim", "tai-nghe", "lot-chuot"}
	// Bigger budgets / explicit priorities pull in monitor and chair.
	pri := strings.Join(in.Priorities, " ")
	if in.Budget >= 6_000_000 || strings.Contains(pri, "man-hinh") || strings.Contains(pri, "monitor") || strings.Contains(pri, "hinh-anh") {
		cats = append(cats, "man-hinh")
	}
	if in.Budget >= 8_000_000 || strings.Contains(pri, "ghe") || strings.Contains(pri, "comfort") || strings.Contains(pri, "thoai-mai") {
		cats = append(cats, "ghe")
	}
	if strings.ToLower(in.Platform) == "laptop" && in.Budget < 6_000_000 {
		// laptop users usually keep their screen
		out := cats[:0]
		for _, c := range cats {
			if c != "man-hinh" {
				out = append(out, c)
			}
		}
		cats = out
	}
	owned := map[string]bool{}
	for _, o := range in.OwnedCategories {
		owned[normalizeCat(o)] = true
	}
	out := []string{}
	for _, c := range cats {
		if !owned[c] {
			out = append(out, c)
		}
	}
	return out
}

func normalizeCat(s string) string {
	n := catalog.Normalize(s)
	n = strings.ReplaceAll(n, " ", "-")
	switch n {
	case "mouse":
		return "chuot"
	case "keyboard", "kb":
		return "ban-phim"
	case "headset", "headphone":
		return "tai-nghe"
	case "monitor":
		return "man-hinh"
	case "chair":
		return "ghe"
	case "mousepad", "pad":
		return "lot-chuot"
	}
	return n
}

func score(c Candidate, in Input, alloc int64) float64 {
	s := c.Rating * 10
	if c.Available <= 0 {
		s -= 1000
	}
	// Prefer close to (but not over) the category allocation.
	if alloc > 0 {
		ratio := float64(c.Price) / float64(alloc)
		if ratio <= 1 {
			s += ratio * 20
		} else {
			s -= (ratio - 1) * 40
		}
	}
	hay := c.SearchText + " " + catalog.Normalize(c.SuitableFor)
	for _, kw := range []string{in.Game, in.Style} {
		for _, tok := range strings.Fields(catalog.Normalize(kw)) {
			if len(tok) >= 3 && strings.Contains(hay, tok) {
				s += 8
			}
		}
	}
	for _, p := range in.Priorities {
		for _, tok := range strings.Fields(catalog.Normalize(strings.ReplaceAll(p, "-", " "))) {
			if len(tok) >= 3 && strings.Contains(hay, tok) {
				s += 5
			}
		}
	}
	return s
}

func reason(c Candidate, in Input) string {
	parts := []string{}
	if in.Game != "" {
		parts = append(parts, fmt.Sprintf("hợp %s", in.Game))
	}
	if c.Rating > 0 {
		parts = append(parts, fmt.Sprintf("đánh giá %.1f/5", c.Rating))
	}
	if c.Available > 0 {
		parts = append(parts, "còn hàng")
	} else {
		parts = append(parts, "tạm hết hàng, cân nhắc món thay thế")
	}
	if in.Style != "" {
		parts = append(parts, "phong cách "+in.Style)
	}
	return strings.Join(parts, ", ")
}

// Recommend picks one candidate per wanted category.
func Recommend(in Input, candidates []Candidate) Result {
	if in.Budget <= 0 {
		in.Budget = 5_000_000
	}
	byCat := map[string][]Candidate{}
	for _, c := range candidates {
		byCat[c.CategorySlug] = append(byCat[c.CategorySlug], c)
	}
	wanted := wantedCategories(in)
	// Renormalize shares over wanted categories.
	shareSum := 0.0
	for _, c := range wanted {
		shareSum += shares[c]
	}
	res := Result{Budget: in.Budget}
	for _, o := range in.OwnedCategories {
		res.SkippedOwned = append(res.SkippedOwned, normalizeCat(o))
	}
	for _, cat := range wanted {
		cands := byCat[cat]
		if len(cands) == 0 {
			continue
		}
		alloc := int64(float64(in.Budget) * shares[cat] / shareSum)
		sorted := append([]Candidate{}, cands...)
		sort.SliceStable(sorted, func(i, j int) bool {
			return score(sorted[i], in, alloc) > score(sorted[j], in, alloc)
		})
		pick := sorted[0]
		alts := []Candidate{}
		for _, c := range sorted[1:] {
			if len(alts) >= 3 {
				break
			}
			alts = append(alts, c)
		}
		res.Picks = append(res.Picks, Pick{
			CategorySlug: cat, CategoryName: pick.CategoryName,
			Item: pick, Reason: reason(pick, in), Alternatives: alts,
		})
		res.Total += pick.Price
	}
	res.Remaining = in.Budget - res.Total
	if res.Total > in.Budget {
		res.OverBudget = true
		res.OverBy = res.Total - in.Budget
		// Concrete downgrade hints: biggest saving swaps first.
		type hint struct {
			text   string
			saving int64
		}
		hints := []hint{}
		for _, p := range res.Picks {
			for _, alt := range p.Alternatives {
				if alt.Price < p.Item.Price && alt.Available > 0 {
					hints = append(hints, hint{
						text:   fmt.Sprintf("Đổi %s (%s) sang %s tiết kiệm %dđ", p.CategoryName, p.Item.Name, alt.Name, p.Item.Price-alt.Price),
						saving: p.Item.Price - alt.Price,
					})
					break
				}
			}
		}
		sort.Slice(hints, func(i, j int) bool { return hints[i].saving > hints[j].saving })
		for _, h := range hints {
			res.DowngradeHints = append(res.DowngradeHints, h.text)
		}
		if len(res.DowngradeHints) == 0 {
			res.DowngradeHints = append(res.DowngradeHints, "Tăng ngân sách hoặc bỏ bớt một danh mục (ví dụ lót chuột) để vừa ngân sách")
		}
	}
	return res
}
