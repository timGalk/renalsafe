package extraction

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// Comparison-only analysis of how a model handled Polish source text. It reads
// a complete saved answer leniently (malformed answers included) and checks
// every source-phrase value against the evidence block it cites.

var phraseFields = []string{"metric", "method", "renal_unit", "dose_text", "dose_unit", "interval_unit"}

var englishMarkers = map[string]bool{"hour": true, "hours": true, "every": true, "half": true, "dose": true, "doses": true,
	"unit": true, "creatinine": true, "clearance": true, "daily": true, "day": true, "days": true, "once": true, "twice": true,
	"usual": true, "normal": true, "reduce": true, "reduced": true, "single": true, "one": true, "the": true, "of": true}

var polishMarkers = regexp.MustCompile(`(?i)[ąćęłńóśźż]|\b(nie|jest|dawk\pL*|pacjent\pL*|nerek|klirens\pL*|oraz|lub|należy|godzin\pL*)\b`)

var polishLetters = strings.NewReplacer("ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z",
	"Ą", "A", "Ć", "C", "Ę", "E", "Ł", "L", "Ń", "N", "Ó", "O", "Ś", "S", "Ź", "Z", "Ż", "Z")

func stripDiacritics(s string) string { return polishLetters.Replace(s) }

// classifyPhrase explains why a value is or is not a literal phrase of its block.
func classifyPhrase(value, block string) string {
	v, b := normalized(value), normalized(block)
	switch {
	case strings.Contains(b, v):
		return "exact"
	case strings.Contains(strings.ToLower(b), strings.ToLower(v)):
		return "case_changed"
	case strings.Contains(strings.ToLower(stripDiacritics(b)), strings.ToLower(stripDiacritics(v))):
		return "diacritics_lost"
	}
	words := strings.FieldsFunc(strings.ToLower(v), func(r rune) bool { return !unicode.IsLetter(r) })
	english := 0
	for _, w := range words {
		if englishMarkers[w] {
			english++
		}
	}
	if len(words) > 0 && english*2 >= len(words) && !polishMarkers.MatchString(v) {
		return "translated_to_english"
	}
	stems := 0
	lower := strings.ToLower(b)
	for _, w := range words {
		// Polish inflection changes word endings: compare a short stem.
		r := []rune(w)
		stem := string(r[:min(len(r), 5, max(3, len(r)-2))])
		if strings.Contains(lower, stem) {
			stems++
		}
	}
	if len(words) > 0 && stems == len(words) {
		return "inflection_or_reordering"
	}
	return "other_unsupported"
}

func textLanguage(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	if polishMarkers.MatchString(s) {
		return "pl"
	}
	return "en"
}

// analyzeLanguage returns nil when the response holds no complete JSON answer.
func analyzeLanguage(response []byte, input SourceInput) map[string]any {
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
	var answer struct {
		Findings []map[string]any `json:"findings"`
	}
	if json.Unmarshal([]byte(envelope.Choices[0].Message.Content), &answer) != nil {
		return nil
	}
	prepared, err := prepareSource(input)
	if err != nil {
		return nil
	}
	blocks := map[string]string{}
	for _, b := range prepared.Evidence {
		blocks[b.ID] = b.Text
	}
	phrases := map[string]int{}
	examples := map[string][]string{}
	bands := map[string]int{}
	summaries, unresolved := map[string]int{}, map[string]int{}
	for _, finding := range answer.Findings {
		if s, ok := finding["summary"].(string); ok {
			summaries[textLanguage(s)]++
		}
		if list, ok := finding["unresolved"].([]any); ok {
			for _, item := range list {
				if s, ok := item.(string); ok {
					unresolved[textLanguage(s)]++
				}
			}
		}
		for _, field := range phraseFields {
			slot, ok := finding[field].(map[string]any)
			if !ok {
				continue
			}
			value, _ := slot["value"].(string)
			id, _ := slot["evidence_id"].(string)
			block, found := blocks[id]
			if value == "" {
				continue
			}
			class := "unknown_evidence"
			if found {
				class = classifyPhrase(value, block)
			}
			// A literal phrase cited from the wrong block is a citation error, not a language one.
			if class != "exact" {
				for _, other := range blocks {
					if strings.Contains(normalized(other), normalized(value)) {
						class = "wrong_block_cited"
						break
					}
				}
			}
			phrases[class]++
			if class != "exact" && len(examples[class]) < 3 {
				examples[class] = append(examples[class], field+": "+value)
			}
		}
		raw, err := json.Marshal(finding["band"])
		var band modelBand
		if err != nil || string(raw) == "null" || json.Unmarshal(raw, &band) != nil {
			continue
		}
		block := blocks[band.EvidenceID]
		lo, loErr := strconv.ParseFloat(strings.ReplaceAll(band.LowerValue, ",", "."), 64)
		hi, hiErr := strconv.ParseFloat(strings.ReplaceAll(band.UpperValue, ",", "."), 64)
		switch {
		case block == "":
			bands["unknown_evidence"]++
		case loErr == nil && hiErr == nil && lo > hi:
			bands["reversed_bounds_copied"]++
		case loErr == nil && hiErr == nil && lo == hi:
			// The schema has no single-value kind (e.g. "residual CrCl 5 ml/min").
			bands["point_value_as_range"]++
		case validBand(band, block):
			bands["symbol_or_dash_as_printed"]++
		case lenientBand(band, block):
			bands["worded_or_descending_understood"]++
		default:
			bands["unsupported"]++
		}
	}
	return map[string]any{"phrase_values": phrases, "phrase_examples": examples, "bands": bands,
		"summary_language": summaries, "unresolved_language": unresolved}
}

func TestClassifyPolishPhrases(t *testing.T) {
	block := "Klirens kreatyniny (ml/min) 26-50 jedna dawka jednostkowa co 12 godzin; mniejszy niż 50 ml/min"
	for value, want := range map[string]string{
		"jedna dawka jednostkowa":    "exact",
		"Jedna Dawka Jednostkowa":    "case_changed",
		"mniejszy niz 50":            "diacritics_lost",
		"one unit dose every 12 h":   "translated_to_english",
		"dawki jednostkowej":         "inflection_or_reordering",
		"podwójna porcja":            "other_unsupported",
		"klirensu kreatyniny":        "inflection_or_reordering",
		"creatinine clearance":       "translated_to_english",
		"godziny":                    "inflection_or_reordering",
		"jedna dawka jednostkowa co": "exact",
	} {
		if got := classifyPhrase(value, block); got != want {
			t.Errorf("%q: got %s, want %s", value, got, want)
		}
	}
	if textLanguage("Pół dawki u pacjentów") != "pl" || textLanguage("Half the unit dose every 24 hours") != "en" {
		t.Error("summary language detection is wrong")
	}
}
