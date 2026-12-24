package catalog

import "testing"

func TestNormalize(t *testing.T) {
	if got := Normalize("Chuột Không Dây Đẹp"); got != "chuot khong day dep" {
		t.Fatalf("got %q", got)
	}
	if got := Normalize("lót chuột"); got != "lot chuot" {
		t.Fatalf("got %q", got)
	}
}

func TestParseNeedQuery(t *testing.T) {
	p := ParseQuery("chuột fps dưới 1 triệu")
	if p.Category != "chuot" || p.MaxPrice != 1000000 {
		t.Fatalf("chuot fps duoi 1 trieu: %+v", p)
	}
	found := false
	for _, term := range p.Terms {
		if term == "fps" {
			found = true
		}
	}
	if !found {
		t.Fatalf("fps term missing: %+v", p.Terms)
	}
	p = ParseQuery("kb duoi 500k")
	if p.Category != "ban-phim" || p.MaxPrice != 500000 {
		t.Fatalf("kb duoi 500k: %+v", p)
	}
	p = ParseQuery("headset tren 2tr")
	if p.Category != "tai-nghe" || p.MinPrice != 2000000 {
		t.Fatalf("headset tren 2tr: %+v", p)
	}
	p = ParseQuery("lot chuot control")
	if p.Category != "lot-chuot" {
		t.Fatalf("lot chuot: %+v", p)
	}
	p = ParseQuery("man hinh 180hz")
	if p.Category != "man-hinh" || p.MaxPrice != 0 {
		t.Fatalf("man hinh 180hz must not parse price: %+v", p)
	}
}

func TestSearchTextSynonyms(t *testing.T) {
	text := SearchText("Bàn phím cơ", "ForgeLab")
	for _, want := range []string{"ban phim", "kb"} {
		found := false
		for _, tok := range []string{text} {
			if contains(tok, want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("search text %q missing %q", text, want)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
