package extraction

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Comparison-only "validator v2": also accepts renal bands printed in words
// ("mniejszy niż 50", "poniżej 20", "20 do 49") and descending dash ranges
// ("50-31"). The application keeps strictBands; v2 only re-scores saved answers.
var lenientBands = bandRules{printed: lenientBand, operator: lenientOperator}

const wordedComparison = `(?i)(?:^|[^\pL])(nie\s+)?(mniejsz\pL*\s+niż|niższ\pL*\s+niż|poniżej|less\s+than|below|większ\pL*\s+niż|wyższ\pL*\s+niż|powyżej|greater\s+than|more\s+than|above|co\s+najmniej|at\s+least)`

var wordedPhrase = regexp.MustCompile(wordedComparison)

// wordedOperator maps a matched phrase, with optional negation, to an operator.
func wordedOperator(negated bool, phrase string) string {
	phrase = strings.ToLower(phrase)
	switch {
	case strings.HasPrefix(phrase, "co") || strings.HasPrefix(phrase, "at"):
		return ">="
	case strings.HasPrefix(phrase, "mniejsz") || strings.HasPrefix(phrase, "niższ") || strings.HasPrefix(phrase, "poniżej") || strings.HasPrefix(phrase, "less") || strings.HasPrefix(phrase, "below"):
		if negated {
			return ">="
		}
		return "<"
	default:
		if negated {
			return "<="
		}
		return ">"
	}
}

func sameOperator(a, b string) bool {
	canonical := map[string]string{"≤": "<=", "≥": ">="}
	if c, ok := canonical[a]; ok {
		a = c
	}
	if c, ok := canonical[b]; ok {
		b = c
	}
	return a == b
}

func numberPattern(v string) string {
	return strings.ReplaceAll(regexp.QuoteMeta(v), `\.`, `[.,]`)
}

// wordedBound reports whether op is printed in words directly before value.
func wordedBound(op, value, text string) bool {
	if !scalarNumber.MatchString(value) {
		return false
	}
	re := regexp.MustCompile(wordedComparison + `\s*` + numberPattern(value) + `(?:[^0-9.,]|$)`)
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		if sameOperator(wordedOperator(m[1] != "", m[2]), op) {
			return true
		}
	}
	return false
}

func lenientOperator(op, quote string) bool {
	if strings.Contains(quote, op) {
		return true
	}
	for _, m := range wordedPhrase.FindAllStringSubmatch(quote, -1) {
		if sameOperator(wordedOperator(m[1] != "", m[2]), op) {
			return true
		}
	}
	return false
}

func lenientBand(b modelBand, text string) bool {
	if validBand(b, text) {
		return true
	}
	n := numberPattern
	symbol := func(op, v string) bool {
		return regexp.MustCompile(regexp.QuoteMeta(op) + `[ \t]*` + n(v) + `([^0-9.,]|$)`).MatchString(text)
	}
	bound := func(op, v string, allowed ...string) bool {
		ok := false
		for _, a := range allowed {
			ok = ok || op == a
		}
		return ok && scalarNumber.MatchString(v) && (symbol(op, v) || wordedBound(op, v, text))
	}
	lower := func() bool { return bound(b.LowerOperator, b.LowerValue, ">", ">=", "≥") }
	upper := func() bool { return bound(b.UpperOperator, b.UpperValue, "<", "<=", "≤") }
	switch b.Kind {
	case "printed_range":
		if b.LowerOperator != "" || b.UpperOperator != "" || !scalarNumber.MatchString(b.LowerValue) || !scalarNumber.MatchString(b.UpperValue) {
			return false
		}
		lo, _ := strconv.ParseFloat(strings.ReplaceAll(b.LowerValue, ",", "."), 64)
		hi, _ := strconv.ParseFloat(strings.ReplaceAll(b.UpperValue, ",", "."), 64)
		if lo >= hi {
			return false
		}
		edge := `(^|[^0-9.,])`
		descending := edge + n(b.UpperValue) + `[ \t]*[-–—][ \t]*` + n(b.LowerValue) + `([^0-9.,]|$)`
		worded := `(?i)` + edge + n(b.LowerValue) + `\s*(do|to|and|a)\s+` + n(b.UpperValue) + `([^0-9.,]|$)`
		return regexp.MustCompile(descending).MatchString(text) || regexp.MustCompile(worded).MatchString(text)
	case "upper_bound":
		return b.LowerValue == "" && b.LowerOperator == "" && upper()
	case "lower_bound":
		return b.UpperValue == "" && b.UpperOperator == "" && lower()
	case "bounded_interval":
		return lower() && upper()
	}
	return false
}

func TestLenientBandsAcceptPrintedWording(t *testing.T) {
	cases := []struct {
		text   string
		band   modelBand
		strict bool
		v2     bool
	}{
		{"gdy klirens kreatyniny jest mniejszy niż 50 ml/min, nie", modelBand{Kind: "upper_bound", UpperOperator: "<", UpperValue: "50"}, false, true},
		{"(klirens kreatyniny poniżej 20 ml/min)", modelBand{Kind: "upper_bound", UpperOperator: "<", UpperValue: "20"}, false, true},
		{"klirensem kreatyniny większym niż 50 ml/min.", modelBand{Kind: "lower_bound", LowerOperator: ">", LowerValue: "50"}, false, true},
		{"w zakresie 20 do 49 ml/min", modelBand{Kind: "printed_range", LowerValue: "20", UpperValue: "49"}, false, true},
		{"   50-31        1,0      12", modelBand{Kind: "printed_range", LowerValue: "31", UpperValue: "50"}, false, true},
		{"26-50 jedna dawka", modelBand{Kind: "printed_range", LowerValue: "26", UpperValue: "50"}, true, true},
		// Negation must never flip into the opposite strict operator.
		{"klirens nie większy niż 50 ml/min", modelBand{Kind: "lower_bound", LowerOperator: ">", LowerValue: "50"}, false, false},
		{"klirens nie większy niż 50 ml/min", modelBand{Kind: "upper_bound", UpperOperator: "<=", UpperValue: "50"}, false, true},
		{"mniejszy niż 50 ml/min", modelBand{Kind: "upper_bound", UpperOperator: "<", UpperValue: "5"}, false, false},
		// Literal descending order matches the text; Validate then rejects lower > upper.
		{"50-31", modelBand{Kind: "printed_range", LowerValue: "50", UpperValue: "31"}, true, true},
	}
	for _, c := range cases {
		if got := validBand(c.band, c.text); got != c.strict {
			t.Errorf("strict %q %+v = %v", c.text, c.band, got)
		}
		if got := lenientBand(c.band, c.text); got != c.v2 {
			t.Errorf("v2 %q %+v = %v", c.text, c.band, got)
		}
	}
	if !lenientOperator("<", "jest mniejszy niż 50") || lenientOperator(">", "jest mniejszy niż 50") {
		t.Error("worded operator support is wrong")
	}
}

// scoreUnderV2 resolves a saved complete answer with the v2 band policy.
func scoreUnderV2(response []byte, input SourceInput, checks string) map[string]any {
	bandPolicy = lenientBands
	defer func() { bandPolicy = strictBands }()
	var envelope struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(response, &envelope) != nil || len(envelope.Choices) != 1 || envelope.Choices[0].FinishReason != "stop" {
		return nil
	}
	prepared, err := prepareSource(input)
	if err != nil {
		return nil
	}
	score := map[string]any{"validator": "v2-worded-and-descending-bands"}
	out, err := resolveModelOutput([]byte(envelope.Choices[0].Message.Content), prepared, input)
	if err == nil {
		err = Validate(out, input)
	}
	if err != nil {
		score["outcome"] = "invalid_output"
		switch err.Error() {
		case "provider output is not a strict finding envelope", "invalid finding envelope", "missing finding field":
			score["outcome"] = "malformed_output"
		}
		score["error"] = err.Error()
		diagnostic, kept, _ := diagnoseFindings(response, input)
		_, formation := draftCandidates(kept, input)
		diagnostic["formation"] = formation
		score["finding_diagnostic"] = diagnostic
		return score
	}
	drafts, formation := draftCandidates(out, input)
	score["outcome"], score["findings"], score["abstain"], score["formation"], score["drafts"] = "ok", len(out.Findings), out.Abstain, formation, drafts
	if checks == "meronem" {
		results, passed := meronemChecks(out)
		score["source_checks"], score["source_checks_passed"], score["source_checks_total"] = results, passed, len(results)
	}
	return score
}

func applyV2(record map[string]any, runDir string, input SourceInput, checks string, write func(string, any)) {
	response, err := os.ReadFile(filepath.Join(runDir, "provider-response.json"))
	if err != nil {
		record["validator_v2"] = map[string]any{"outcome": record["outcome"], "note": "no complete answer to re-score"}
		return
	}
	score := scoreUnderV2(response, input, checks)
	if score == nil {
		record["validator_v2"] = map[string]any{"outcome": record["outcome"], "note": "no complete answer to re-score"}
		return
	}
	if drafts, ok := score["drafts"]; ok {
		write(filepath.Join(runDir, "candidates-v2.json"), drafts)
		delete(score, "drafts")
	}
	record["validator_v2"] = score
}
