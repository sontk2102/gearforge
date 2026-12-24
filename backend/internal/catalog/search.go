// Package catalog holds search normalization and need-query parsing.
package catalog

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var diacritics = map[rune]rune{}

func init() {
	groups := map[rune]string{
		'a': "àáảãạăằắẳẵặâầấẩẫậä",
		'e': "èéẻẽẹêềếểễệë",
		'i': "ìíỉĩịï",
		'o': "òóỏõọôồốổỗộơờớởỡợö",
		'u': "ùúủũụưừứửữựü",
		'y': "ỳýỷỹỵ",
		'd': "đ",
		'n': "ñ",
		'c': "ç",
	}
	for base, chars := range groups {
		for _, c := range chars {
			diacritics[c] = base
			diacritics[unicode.ToUpper(c)] = base
		}
	}
}

// Normalize lowercases and strips Vietnamese diacritics.
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if base, ok := diacritics[r]; ok {
			b.WriteRune(base)
		} else {
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "-", " ")
	out = strings.Join(strings.Fields(out), " ")
	return out
}

func Slugify(s string) string {
	n := Normalize(s)
	var b strings.Builder
	lastDash := false
	for _, r := range n {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// Synonyms maps a normalized token/phrase to extra search terms.
var Synonyms = map[string][]string{
	"kb":        {"phim", "ban phim", "keyboard"},
	"keyboard":  {"phim", "ban phim"},
	"headset":   {"tai nghe"},
	"headphone": {"tai nghe"},
	"earphone":  {"tai nghe"},
	"mouse":     {"chuot"},
	"monitor":   {"man hinh"},
	"chair":     {"ghe"},
	"pad":       {"lot chuot"},
	"mousepad":  {"lot chuot"},
	"lot":       {"lot chuot"},
	"switch":    {"phim co"},
	"wireless":  {"khong day"},
	"khong day": {"wireless"},
	"co day":    {"wired"},
	"nhe":       {"nhe", "lightweight"},
	"fps":       {"fps", "ban sung"},
	"moba":      {"moba"},
}

// CategoryAliases maps normalized phrases to category slugs.
var CategoryAliases = []struct {
	Phrase string
	Slug   string
}{
	{"lot chuot", "lot-chuot"},
	{"mousepad", "lot-chuot"},
	{"ban phim", "ban-phim"},
	{"keyboard", "ban-phim"},
	{"tai nghe", "tai-nghe"},
	{"headset", "tai-nghe"},
	{"headphone", "tai-nghe"},
	{"man hinh", "man-hinh"},
	{"monitor", "man-hinh"},
	{"chuot", "chuot"},
	{"mouse", "chuot"},
	{"phim", "ban-phim"},
	{"kb", "ban-phim"},
	{"ghe", "ghe"},
	{"chair", "ghe"},
}

type ParsedQuery struct {
	Terms    []string // normalized tokens to match in search_text
	Category string   // detected category slug, may be empty
	MaxPrice int64
	MinPrice int64
	Original string
	Keywords []string // fps/moba/office...
}

var priceRe = regexp.MustCompile(`(duoi|tren|tu|toi da|nho hon|lon hon|<=?|>=?)?\s*(\d+(?:[.,]\d+)?)\s*(trieu|tr|cu|k|nghin|ngan|vnd|d)?\b`)

// ParseQuery understands basic need queries like "chuot fps duoi 1 trieu",
// "kb duoi 500k", "tai nghe tren 2tr".
func ParseQuery(q string) ParsedQuery {
	norm := Normalize(q)
	p := ParsedQuery{Original: q}
	rest := " " + norm + " "

	// Price phrases: only treat a number as price when it has a unit or a
	// comparison word, so "chuot 502" stays a model search.
	for _, m := range priceRe.FindAllStringSubmatchIndex(rest, -1) {
		full := rest[m[0]:m[1]]
		comp, numStr, unit := "", "", ""
		if m[2] >= 0 {
			comp = rest[m[2]:m[3]]
		}
		numStr = rest[m[4]:m[5]]
		if m[6] >= 0 {
			unit = rest[m[6]:m[7]]
		}
		if comp == "" && unit == "" {
			continue
		}
		if unit == "" && comp != "" && !strings.ContainsAny(full, "0123456789") {
			continue
		}
		num, err := strconv.ParseFloat(strings.ReplaceAll(numStr, ",", "."), 64)
		if err != nil {
			continue
		}
		var amount int64
		switch unit {
		case "trieu", "tr", "cu":
			amount = int64(num * 1_000_000)
		case "k", "nghin", "ngan":
			amount = int64(num * 1_000)
		default:
			amount = int64(num)
			if amount < 1000 {
				continue // likely not a price
			}
		}
		switch comp {
		case "tren", "tu", "lon hon", ">", ">=":
			p.MinPrice = amount
		default: // duoi / toi da / bare amount with unit => budget ceiling
			p.MaxPrice = amount
		}
		rest = strings.Replace(rest, full, " ", 1)
	}

	// Category detection (longest phrases first via CategoryAliases order).
	for _, a := range CategoryAliases {
		if strings.Contains(rest, " "+a.Phrase+" ") || strings.Contains(rest, " "+a.Phrase) {
			if p.Category == "" {
				p.Category = a.Slug
			}
			rest = strings.ReplaceAll(rest, a.Phrase, " ")
		}
	}

	stop := map[string]bool{"cho": true, "va": true, "gia": true, "re": true, "tot": true, "nao": true, "tim": true, "mua": true, "duoi": true, "tren": true}
	for _, tok := range strings.Fields(rest) {
		if stop[tok] || len(tok) < 2 {
			continue
		}
		switch tok {
		case "fps", "moba", "rpg", "office", "van", "phong", "stream", "hoc", "lam", "viec":
			p.Keywords = append(p.Keywords, tok)
		}
		p.Terms = append(p.Terms, tok)
		if syns, ok := Synonyms[tok]; ok {
			// keep synonym as alternative handled by caller via ExpandTerm
			_ = syns
		}
	}
	return p
}

// ExpandTerm returns the term plus synonyms (each may be a phrase).
func ExpandTerm(term string) []string {
	out := []string{term}
	out = append(out, Synonyms[term]...)
	return out
}

// SearchText builds the normalized index text for a product.
func SearchText(parts ...string) string {
	joined := Normalize(strings.Join(parts, " "))
	extra := []string{}
	for phrase, syns := range Synonyms {
		if strings.Contains(" "+joined+" ", " "+phrase+" ") {
			extra = append(extra, syns...)
		}
	}
	// Category synonyms so "kb"/"headset" hit products too.
	for _, a := range CategoryAliases {
		if strings.Contains(joined, Normalize(strings.ReplaceAll(a.Slug, "-", " "))) {
			extra = append(extra, a.Phrase)
		}
	}
	return Normalize(joined + " " + strings.Join(extra, " "))
}
