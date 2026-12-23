package moderation

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// Result describes a text safety check decision.
type Result struct {
	Allowed  bool
	Category string
	Reason   string
}

type regexRule struct {
	re       *regexp.Regexp
	category string
}

// Filter validates user-supplied text against safety rules blocking abuse,
// personal lives, families, caste, or region topics.
type Filter struct {
	mu             sync.RWMutex
	wordTerms      map[string]string
	substringTerms map[string]string
	regexTerms     []regexRule
}

// DefaultFilter returns the baseline server-side filter.
// LoadFromDB merges active PostgreSQL blocklist_terms on top of this baseline.
func DefaultFilter() *Filter {
	words := map[string]string{
		"abuse":    "abuse",
		"abusive":  "abuse",
		"fuck":     "abuse",
		"fucking":  "abuse",
		"shit":     "abuse",
		"bitch":    "abuse",
		"bastard":  "abuse",
		"asshole":  "abuse",
		"slur":     "abuse",
		"lanja":    "abuse",
		"puka":     "abuse",
		"modda":    "abuse",
		"dengu":    "abuse",
		"erripuka": "abuse",
		"caste":    "caste",
		"casteism": "caste",
		"casteist": "caste",
		"family":   "family",
		"wife":     "family",
		"husband":  "family",
		"divorce":  "family",
		"affair":   "personal",
		"personal": "personal",
		"region":   "region",
		"regional": "region",
	}
	substrings := map[string]string{
		"personallife": "personal",
		"familydrama":  "family",
		"castewar":     "caste",
		"regionwar":    "region",
	}
	return &Filter{
		wordTerms:      words,
		substringTerms: substrings,
	}
}

// AddTerm adds a single term loaded from blocklist_terms.
func (f *Filter) AddTerm(term, category, matchMode string) {
	t := strings.TrimSpace(strings.ToLower(term))
	if t == "" {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch matchMode {
	case "substring":
		compact := strings.Join(tokenizeNormalized(t), "")
		if compact != "" {
			f.substringTerms[compact] = category
		}
	case "regex":
		if re, err := regexp.Compile("(?i)" + term); err == nil {
			f.regexTerms = append(f.regexTerms, regexRule{re: re, category: category})
		}
	default:
		toks := tokenizeNormalized(t)
		if len(toks) == 1 {
			f.wordTerms[toks[0]] = category
		} else if len(toks) > 1 {
			f.substringTerms[strings.Join(toks, "")] = category
		}
	}
}

// CheckFields validates every named text field and returns the first failing field.
func (f *Filter) CheckFields(fields map[string]string) (string, Result) {
	for name, val := range fields {
		if res := f.Check(val); !res.Allowed {
			return name, res
		}
	}
	return "", Result{Allowed: true}
}

// Check normalizes input (lowercase, leetspeak fold, punctuation/spacing collapse)
// and rejects disallowed terms.
func (f *Filter) Check(input string) Result {
	if strings.TrimSpace(input) == "" {
		return Result{Allowed: true}
	}
	tokens := tokenizeNormalized(input)
	compact := strings.Join(tokens, "")

	f.mu.RLock()
	defer f.mu.RUnlock()

	for _, tok := range tokens {
		if cat, bad := f.wordTerms[tok]; bad {
			return Result{Allowed: false, Category: cat, Reason: "blocked topic: " + cat}
		}
		squeezed := squeezeRepeats(tok)
		if cat, bad := f.wordTerms[squeezed]; bad {
			return Result{Allowed: false, Category: cat, Reason: "blocked topic: " + cat}
		}
	}

	if isSpacedLetters(tokens) {
		if cat, bad := f.wordTerms[compact]; bad {
			return Result{Allowed: false, Category: cat, Reason: "blocked topic: " + cat}
		}
	}
	for phrase, cat := range f.substringTerms {
		if strings.Contains(compact, phrase) {
			return Result{Allowed: false, Category: cat, Reason: "blocked topic: " + cat}
		}
	}
	for _, rr := range f.regexTerms {
		if rr.re.MatchString(input) {
			return Result{Allowed: false, Category: rr.category, Reason: "blocked topic: " + rr.category}
		}
	}
	return Result{Allowed: true}
}

// ReservedHandles are blocked from user registration to avoid impersonation.
var ReservedHandles = []string{
	"admin", "administrator", "moderator", "mod", "staff", "system",
	"tfiyuvatha", "tfi_yuvatha", "support", "official", "root", "bot",
}

func IsReservedHandle(handle string) bool {
	return slices.Contains(ReservedHandles, strings.ToLower(strings.TrimSpace(handle)))
}

func tokenizeNormalized(s string) []string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(s) {
		r = foldLeetspeak(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.Fields(b.String())
}

func foldLeetspeak(r rune) rune {
	switch r {
	case '@', '4':
		return 'a'
	case '3':
		return 'e'
	case '1', '!':
		return 'i'
	case '0':
		return 'o'
	case '$', '5':
		return 's'
	case '7':
		return 't'
	default:
		return r
	}
}

func squeezeRepeats(s string) string {
	if len(s) <= 2 {
		return s
	}
	var b strings.Builder
	var prev rune
	run := 0
	for _, r := range s {
		if r == prev {
			run++
			if run <= 1 {
				b.WriteRune(r)
			}
		} else {
			prev = r
			run = 1
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isSpacedLetters(tokens []string) bool {
	if len(tokens) < 3 {
		return false
	}
	single := 0
	for _, t := range tokens {
		if len([]rune(t)) == 1 {
			single++
		}
	}
	return single == len(tokens)
}