// Author: Tsimur Halkin
// Written with the help of Claude Code, an AI coding assistant by Anthropic.

package extraction

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"renalsafe/core/internal/domain"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type comparisonModel struct {
	// Provider is "modal" (default) or "openai", the unchanged production adapter.
	Provider  string         `json:"provider,omitempty"`
	Label     string         `json:"label"`
	Endpoint  string         `json:"endpoint"`
	Model     string         `json:"model"`
	APIKeyEnv string         `json:"api_key_env"`
	Settings  map[string]any `json:"settings"`
	// Prices are used only by the runner's cost accounting.
	Price map[string]float64 `json:"price_usd_per_mtok,omitempty"`
}

type comparisonDocument struct {
	ProductID string         `json:"product_id"`
	Substance string         `json:"active_substance"`
	Context   domain.Context `json:"context"`
	Checks    string         `json:"checks,omitempty"`
}

var comparisonLabel = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
var modalKeyName = regexp.MustCompile(`^MODAL_[A-Z0-9_]+$`)

// candidateDraft is the offline equivalent of "Review and prepare pending rule":
// the same prefill as the review form plus the qualifiers SaveExtraction retains.
// It never touches the database and is never approved.
type candidateDraft struct {
	FindingIndex    int               `json:"finding_index"`
	Summary         string            `json:"summary"`
	Kind            string            `json:"kind"`
	ChunkID         string            `json:"chunk_id,omitempty"`
	Band            map[string]string `json:"printed_band,omitempty"`
	Interval        string            `json:"interval,omitempty"`
	ProposedMetric  string            `json:"proposed_metric,omitempty"`
	Rule            domain.Rule       `json:"rule"`
	Prefilled       []string          `json:"prefilled"`
	HumanDecisions  []string          `json:"human_decisions"`
	Issues          []string          `json:"issues"`
	Formable        bool              `json:"formable"`
	ApprovalBlocked bool              `json:"approval_blocked_by_qualifiers"`
}

type formationSummary struct {
	Findings           int      `json:"findings"`
	Banded             int      `json:"banded_findings"`
	NonBanded          int      `json:"non_banded_findings"`
	Formable           int      `json:"formable_candidates"`
	WithIssues         int      `json:"candidates_with_issues"`
	ApprovalBlocked    int      `json:"approval_blocked_by_qualifiers"`
	MeanHumanDecisions float64  `json:"mean_human_decisions"`
	MeanQualifiers     float64  `json:"mean_retained_qualifiers"`
	Bands              []string `json:"bands"`
}

var qualifierFields = []string{"condition", "population", "route", "indication", "loading_dose", "maintenance_dose", "dialysis", "daily_maximum", "monitoring", "dependency"}

func draftCandidates(out ExtractionOutput, input SourceInput) ([]candidateDraft, formationSummary) {
	drafts := make([]candidateDraft, 0, len(out.Findings))
	summary := formationSummary{Findings: len(out.Findings), Bands: []string{}}
	decisions, qualifiers := 0, 0
	for index, finding := range out.Findings {
		d := draftCandidate(index, finding, input)
		drafts = append(drafts, d)
		if d.Band != nil {
			summary.Banded++
			summary.Bands = append(summary.Bands, bandKey(d.Band))
		} else {
			summary.NonBanded++
		}
		if d.Formable {
			summary.Formable++
		}
		if len(d.Issues) > 0 {
			summary.WithIssues++
		}
		if d.ApprovalBlocked {
			summary.ApprovalBlocked++
		}
		decisions += len(d.HumanDecisions)
		if d.Rule.Conditions != nil {
			qualifiers += len(d.Rule.Conditions.Unmodeled)
		}
	}
	if n := len(out.Findings); n > 0 {
		summary.MeanHumanDecisions = float64(decisions) / float64(n)
		summary.MeanQualifiers = float64(qualifiers) / float64(n)
	}
	return drafts, summary
}

func bandKey(band map[string]string) string {
	return band["lower_operator"] + band["lower_value"] + ".." + band["upper_operator"] + band["upper_value"] + " " + band["renal_unit"]
}

func draftCandidate(index int, finding ExtractionFinding, input SourceInput) candidateDraft {
	d := candidateDraft{FindingIndex: index, Summary: finding.Summary, Prefilled: []string{}, HumanDecisions: []string{"action"}, Issues: []string{}}
	values := map[string]string{}
	var anchor *ExtractionFact
	for i, fact := range finding.Facts {
		if _, seen := values[fact.Field]; !seen {
			values[fact.Field] = fact.Value
		}
		if fact.Field == "dose_text" && (anchor == nil || anchor.Field != "dose_text") || anchor == nil {
			anchor = &finding.Facts[i]
		}
	}
	d.Rule = domain.Rule{Context: input.Context, Status: "PENDING", Unit: values["renal_unit"]}

	if anchor == nil {
		d.Issues = append(d.Issues, "no cited fact to anchor the candidate quotation")
	} else {
		d.ChunkID = anchor.ChunkID
		d.Rule.Citation.Quote = anchor.Quote
		found := false
		for _, passage := range input.Passages {
			if passage.ID == anchor.ChunkID {
				found = true
				d.Rule.Citation.Section = passage.Section
				if strings.Count(passage.Text, anchor.Quote) != 1 {
					d.Issues = append(d.Issues, "anchor quotation is not unique in its passage; reviewer must widen it")
				}
			}
		}
		if !found {
			d.Issues = append(d.Issues, "anchor passage is not part of the source input")
		}
	}

	switch {
	case values["dose_text"] != "":
		d.Rule.DoseText = values["dose_text"]
		d.Prefilled = append(d.Prefilled, "dose_text")
	case values["dose_value"] != "":
		d.Rule.DoseText = strings.TrimSpace(values["dose_value"] + " " + values["dose_unit"])
		d.Prefilled = append(d.Prefilled, "dose_text")
	}
	if values["interval_value"] != "" {
		d.Interval = strings.TrimSpace(values["interval_value"] + " " + values["interval_unit"])
		d.Prefilled = append(d.Prefilled, "interval")
	}

	// The prompt forbids assuming an estimation method, so the executable metric
	// always needs a human; a literal method name only yields a proposal.
	d.HumanDecisions = append(d.HumanDecisions, "renal_metric")
	method := strings.ToLower(values["method"])
	switch {
	case strings.Contains(method, "cockcroft"):
		d.ProposedMetric = string(domain.CrCl)
	case strings.Contains(method, "ckd-epi"):
		d.ProposedMetric = string(domain.EGFR)
	}

	if values["lower_value"] == "" && values["upper_value"] == "" {
		d.Kind = "non_banded"
		d.Issues = append(d.Issues, "no renal band: retain as a non-executable finding")
	} else {
		d.Kind = "banded"
		d.Band = map[string]string{}
		for _, field := range []string{"metric", "method", "renal_unit", "lower_value", "lower_operator", "upper_value", "upper_operator"} {
			if values[field] != "" {
				d.Band[field] = values[field]
			}
		}
		d.Prefilled = append(d.Prefilled, "renal_range")
		rangeOK := true
		if values["lower_value"] != "" {
			lower, err := strconv.ParseFloat(values["lower_value"], 64)
			rangeOK = rangeOK && err == nil
			d.Rule.Range.Lower = lower
			switch values["lower_operator"] {
			case ">":
			case ">=", "≥":
				d.Rule.Range.LowerInclusive = true
			default:
				d.HumanDecisions = append(d.HumanDecisions, "lower_bound_inclusivity")
			}
		} else {
			d.Rule.Range.LowerInclusive = true
		}
		if values["upper_value"] != "" {
			upper, err := strconv.ParseFloat(values["upper_value"], 64)
			rangeOK = rangeOK && err == nil
			d.Rule.Range.Upper = &upper
			switch values["upper_operator"] {
			case "<":
			case "<=", "≤":
				d.Rule.Range.UpperInclusive = true
			default:
				d.HumanDecisions = append(d.HumanDecisions, "upper_bound_inclusivity")
			}
		}
		if !rangeOK || !d.Rule.Range.Valid() {
			d.Issues = append(d.Issues, "renal band does not form a valid interval")
		}
		if d.Rule.DoseText == "" && d.Interval == "" {
			d.Issues = append(d.Issues, "banded finding has neither an adjusted dose nor an interval")
		}
		d.Formable = rangeOK && d.Rule.Range.Valid() && (d.Rule.DoseText != "" || d.Interval != "") && d.Rule.Citation.Quote != "" && d.ChunkID != ""
	}

	// Mirror SaveExtraction: never drop unresolved or non-executable qualifiers.
	unmodeled := append([]string{}, finding.Unresolved...)
	for _, fact := range finding.Facts {
		for _, field := range qualifierFields {
			if fact.Field == field {
				unmodeled = append(unmodeled, fact.Field+": "+fact.Value)
			}
		}
	}
	if len(unmodeled) > 0 {
		d.Rule.Conditions = &domain.RuleConditions{Unmodeled: unmodeled}
		d.ApprovalBlocked = true
	}
	return d
}

func readJSON(path string, out any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	return decoder.Decode(out)
}

func loadComparison(modelsPath, documentsPath string) ([]comparisonModel, []comparisonDocument, error) {
	var models struct {
		Models []comparisonModel `json:"models"`
	}
	var documents struct {
		Documents []comparisonDocument `json:"documents"`
	}
	if err := readJSON(modelsPath, &models); err != nil {
		return nil, nil, fmt.Errorf("models config: %w", err)
	}
	if err := readJSON(documentsPath, &documents); err != nil {
		return nil, nil, fmt.Errorf("documents config: %w", err)
	}
	seen := map[string]bool{}
	for i, m := range models.Models {
		if !comparisonLabel.MatchString(m.Label) || seen[m.Label] {
			return nil, nil, fmt.Errorf("model %d needs a unique lowercase label", i)
		}
		seen[m.Label] = true
		switch m.Provider {
		case "", "modal":
			if m.APIKeyEnv == "" {
				models.Models[i].APIKeyEnv = "MODAL_API_KEY"
			} else if !modalKeyName.MatchString(m.APIKeyEnv) {
				return nil, nil, fmt.Errorf("model %s: api_key_env must be a MODAL_* variable name", m.Label)
			}
		case "openai":
			// Production adapter: fixed endpoint and settings, so none may be configured.
			if m.Endpoint != "" || len(m.Settings) != 0 || m.APIKeyEnv != "" && m.APIKeyEnv != "OPENAI_API_KEY" {
				return nil, nil, fmt.Errorf("model %s: the openai provider takes no endpoint, settings or other key", m.Label)
			}
			models.Models[i].APIKeyEnv = "OPENAI_API_KEY"
		default:
			return nil, nil, fmt.Errorf("model %s: provider must be modal or openai", m.Label)
		}
	}
	for i, d := range documents.Documents {
		if !comparisonLabel.MatchString(d.ProductID) || !d.Context.Valid() || d.Checks != "" && d.Checks != "meronem" {
			return nil, nil, fmt.Errorf("document %d needs a product_id, a complete context and known checks", i)
		}
	}
	if len(models.Models) == 0 || len(documents.Documents) == 0 {
		return nil, nil, fmt.Errorf("configure at least one model and one document")
	}
	return models.Models, documents.Documents, nil
}

// savedAnswer reads a raw provider response in either wire format: Chat
// Completions (Modal) or the OpenAI Responses API. finish is "stop" for a
// complete answer and "length" when the output cap was reached.
func savedAnswer(response []byte) (content, finish string, ok bool) {
	var envelope struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Status            string `json:"status"`
		IncompleteDetails *struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Output []struct {
			Type    string `json:"type"`
			Role    string `json:"role"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if json.Unmarshal(response, &envelope) != nil {
		return "", "", false
	}
	if len(envelope.Choices) == 1 {
		return envelope.Choices[0].Message.Content, envelope.Choices[0].FinishReason, true
	}
	switch envelope.Status {
	case "completed":
		texts := []string{}
		for _, item := range envelope.Output {
			if item.Type == "message" && item.Role == "assistant" {
				for _, part := range item.Content {
					if part.Type == "output_text" {
						texts = append(texts, part.Text)
					}
				}
			}
		}
		if len(texts) == 1 {
			return texts[0], "stop", true
		}
	case "incomplete":
		if envelope.IncompleteDetails != nil && envelope.IncompleteDetails.Reason == "max_output_tokens" {
			return "", "length", true
		}
	}
	return "", "", false
}

func outcome(callErr error, capture *captureLiveResponse) string {
	switch {
	case callErr == nil:
		return "ok"
	case capture.errorKind != "":
		return strings.ToLower(capture.errorKind)
	case capture.status != 0 && capture.status != http.StatusOK:
		return "http_error"
	}
	if _, finish, ok := savedAnswer(capture.body); ok && finish == "length" {
		return "truncated"
	}
	switch callErr.Error() {
	case "provider output is not a strict finding envelope", "invalid finding envelope", "missing finding field":
		return "malformed_output"
	}
	if strings.HasPrefix(callErr.Error(), "provider") {
		return "provider_error"
	}
	return "invalid_output"
}

// Explicit opt-in: one paid request per model, document and repeat; no retries.
func TestLiveModelComparison(t *testing.T) {
	if os.Getenv("RENALSAFE_LIVE_COMPARISON") != "1" {
		t.Skip("live model comparison: run experiments/modal-comparison/run.py")
	}
	models, documents, err := loadComparison(os.Getenv("RENALSAFE_COMPARISON_MODELS"), os.Getenv("RENALSAFE_COMPARISON_DOCUMENTS"))
	if err != nil {
		t.Fatal(err)
	}
	dir := os.Getenv("RENALSAFE_COMPARISON_OUTPUT_DIR")
	if dir == "" {
		t.Fatal("RENALSAFE_COMPARISON_OUTPUT_DIR is required")
	}
	repeats, err := strconv.Atoi(os.Getenv("RENALSAFE_COMPARISON_REPEATS"))
	if err != nil || repeats < 1 || repeats > 5 {
		t.Fatal("RENALSAFE_COMPARISON_REPEATS must be between 1 and 5")
	}
	timeoutSeconds, err := strconv.Atoi(os.Getenv("RENALSAFE_LIVE_HTTP_TIMEOUT_SECONDS"))
	if err != nil || timeoutSeconds < 1 || timeoutSeconds > 600 {
		t.Fatal("live HTTP timeout must be between 1 and 600 seconds")
	}
	keys := []string{}
	for _, m := range models {
		if os.Getenv(m.APIKeyEnv) == "" {
			t.Fatalf("%s is missing for model %s", m.APIKeyEnv, m.Label)
		}
		keys = append(keys, os.Getenv(m.APIKeyEnv))
	}
	// write is called from per-model goroutines, so it reports with t.Error.
	write := func(path string, value any) {
		b, e := json.MarshalIndent(value, "", "  ")
		text := string(b)
		for _, key := range keys {
			text = strings.ReplaceAll(text, key, "[REDACTED]")
		}
		if e == nil {
			e = os.MkdirAll(filepath.Dir(path), 0700)
		}
		if e == nil {
			e = os.WriteFile(path, []byte(text+"\n"), 0600)
		}
		if e != nil {
			t.Errorf("cannot write %s: %v", path, e)
		}
	}

	root := filepath.Clean(repoRoot)
	inputs := make([]SourceInput, len(documents))
	for i, doc := range documents {
		loadCtx, cancel := context.WithTimeout(t.Context(), time.Minute)
		input, err := pinnedSource(loadCtx, root, doc.ProductID, doc.Context)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		inputs[i] = input
		write(filepath.Join(dir, "sources", doc.ProductID+".json"), input)
	}
	for _, m := range models {
		if _, _, _, err := comparisonProvider(m); err != nil {
			t.Fatalf("model %s: %v", m.Label, err)
		}
	}

	// Models run concurrently on their own endpoints; each model's requests stay
	// sequential, in document order, so no endpoint sees parallel load from us.
	var mu sync.Mutex
	var wg sync.WaitGroup
	runs := []map[string]any{}
	for _, m := range models {
		wg.Add(1)
		go func(m comparisonModel) {
			defer wg.Done()
			for i, doc := range documents {
				input := inputs[i]
				for repeat := 1; repeat <= repeats; repeat++ {
					record := runComparison(m, doc, input, repeat, dir, timeoutSeconds, write)
					mu.Lock()
					runs = append(runs, record)
					mu.Unlock()
					t.Logf("%s / %s / run %d: %s in %.1fs", m.Label, doc.ProductID, repeat, record["outcome"], record["elapsed_seconds"])
				}
			}
		}(m)
	}
	wg.Wait()
	sort.SliceStable(runs, func(i, j int) bool {
		a, b := runs[i], runs[j]
		return fmt.Sprint(a["label"], a["product_id"], a["repeat"]) < fmt.Sprint(b["label"], b["product_id"], b["repeat"])
	})
	write(filepath.Join(dir, "runs.json"), runs)
	t.Log("Comparison artifacts:", dir)
}

// comparisonProvider builds a model's provider: a Modal chat endpoint, or the
// production OpenAI adapter exactly as the application configures it.
func comparisonProvider(m comparisonModel) (Provider, *http.Client, map[string]any, error) {
	if m.Provider == "openai" {
		p, err := NewOpenAI(os.Getenv(m.APIKeyEnv), m.Model)
		if err != nil {
			return nil, nil, nil, err
		}
		return p, p.client, map[string]any{"api": "responses", "max_output_tokens": 10000, "reasoning_effort": ReasoningEffort,
			"text_format": "json_schema strict", "store": false, "truncation": "disabled"}, nil
	}
	p, err := newModalProvider(os.Getenv(m.APIKeyEnv), m.Endpoint, m.Model, m.Settings)
	if err != nil {
		return nil, nil, nil, err
	}
	return p, p.client, p.GenerationSettings(), nil
}

// Saved run paths are relative to the repository root, so results stay usable
// after the repository is moved or cloned.
const repoRoot = "../../.."

func repoPath(path string) string {
	root, _ := filepath.Abs(repoRoot)
	abs, _ := filepath.Abs(path)
	if rel, err := filepath.Rel(root, abs); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return abs
}

func fromRepo(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(repoRoot, filepath.FromSlash(path))
}

// runComparison makes one paid request and saves its artifacts and summary.
func runComparison(m comparisonModel, doc comparisonDocument, input SourceInput, repeat int, dir string, timeoutSeconds int, write func(string, any)) map[string]any {
	runDir := filepath.Join(dir, "runs", m.Label, doc.ProductID, "run-"+strconv.Itoa(repeat))
	record := map[string]any{"label": m.Label, "requested_model": m.Model, "product_id": doc.ProductID,
		"active_substance": doc.Substance, "repeat": repeat, "source_digest": domain.Digest(input),
		"rules_created": 0, "rules_approved": 0, "run_dir": repoPath(runDir)}
	provider, client, settings, _ := comparisonProvider(m)
	capture := &captureLiveResponse{base: http.DefaultTransport}
	client.Transport = capture
	client.Timeout = time.Duration(timeoutSeconds) * time.Second
	record["provider"] = ProviderName(provider)
	record["generation_settings"] = settings
	record["prompt_schema_hash"] = ProviderManifest(provider)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds+20)*time.Second)
	started := time.Now()
	result, callErr := provider.Extract(ctx, input)
	cancel()
	record["elapsed_seconds"] = time.Since(started).Seconds()
	record["response_header_seconds"] = capture.headerSeconds
	record["http_status"] = capture.status
	record["outcome"] = outcome(callErr, capture)
	if len(capture.body) > 0 {
		var response map[string]any
		if json.Unmarshal(capture.body, &response) == nil {
			write(filepath.Join(runDir, "provider-response.json"), response)
			record["usage"] = response["usage"]
			record["returned_model"] = response["model"]
		}
	}
	if callErr != nil {
		record["error"] = callErr.Error()
	} else {
		drafts, formation := draftCandidates(result.Output, input)
		record["returned_model"] = result.Model
		record["findings"] = len(result.Output.Findings)
		record["abstain"] = result.Output.Abstain
		record["formation"] = formation
		write(filepath.Join(runDir, "result.json"), result)
		write(filepath.Join(runDir, "candidates.json"), drafts)
		if doc.Checks == "meronem" {
			checks, passed := meronemChecks(result.Output)
			record["source_checks"] = checks
			record["source_checks_passed"] = passed
			record["source_checks_total"] = len(checks)
		}
	}
	if record["outcome"] == "invalid_output" || record["outcome"] == "malformed_output" {
		applyDiagnostic(record, runDir, capture.body, input, doc.Checks, write)
	}
	write(filepath.Join(runDir, "summary.json"), record)
	return record
}

func meronemChecks(out ExtractionOutput) (map[string]bool, int) {
	checks := reviewMeronemSource(out)
	passed := 0
	for _, ok := range checks {
		if ok {
			passed++
		}
	}
	return checks, passed
}

// diagnoseFindings re-validates each finding of a complete but rejected answer
// on its own, with the production resolver and validator. It is a comparison
// diagnostic only: the run outcome stays as the validator decided, and the
// findings it keeps are never saved as candidates.
func diagnoseFindings(response []byte, input SourceInput) (map[string]any, ExtractionOutput, bool) {
	content, finish, ok := savedAnswer(response)
	if !ok || finish != "stop" {
		return nil, ExtractionOutput{}, false
	}
	failures := []map[string]any{}
	kept := ExtractionOutput{Findings: []ExtractionFinding{}}
	var wire struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if json.Unmarshal([]byte(content), &wire) != nil || wire.Findings == nil {
		failures = append(failures, map[string]any{"finding": 0, "error": "answer is not a JSON object with a findings array"})
		return map[string]any{"findings": 0, "valid_findings": 0, "failures": failures}, kept, true
	}
	prepared, err := prepareSource(input)
	if err != nil {
		return nil, kept, false
	}
	for i, finding := range wire.Findings {
		single, _ := json.Marshal(map[string]any{"abstain": false, "reason": "", "findings": []json.RawMessage{finding}})
		out, err := resolveModelOutput(single, prepared, input)
		if err == nil {
			err = Validate(out, input)
		}
		if err != nil {
			failures = append(failures, map[string]any{"finding": i + 1, "error": strings.TrimPrefix(err.Error(), "finding 1: ")})
			continue
		}
		kept.Findings = append(kept.Findings, out.Findings...)
	}
	return map[string]any{"findings": len(wire.Findings), "valid_findings": len(kept.Findings), "failures": failures}, kept, true
}

func applyDiagnostic(record map[string]any, runDir string, response []byte, input SourceInput, checks string, write func(string, any)) {
	diagnostic, kept, ok := diagnoseFindings(response, input)
	if !ok {
		return
	}
	drafts, formation := draftCandidates(kept, input)
	diagnostic["formation"] = formation
	if checks == "meronem" {
		results, passed := meronemChecks(kept)
		diagnostic["source_checks"] = results
		diagnostic["source_checks_passed"] = passed
		diagnostic["source_checks_total"] = len(results)
	}
	diagnostic["note"] = "Diagnostic only: each finding re-validated alone after the whole answer was rejected."
	record["finding_diagnostic"] = diagnostic
	write(filepath.Join(runDir, "diagnostic-candidates.json"), drafts)
}

// Re-score a saved comparison with the current harness, without new requests:
// reclassify outcomes, recompute Meronem checks and re-apply the diagnostic.
// Provider responses are never modified.
func TestRecordedComparisonDiagnostic(t *testing.T) {
	dir := os.Getenv("RENALSAFE_COMPARISON_REDIAGNOSE")
	if dir == "" {
		t.Skip("set RENALSAFE_COMPARISON_REDIAGNOSE to a saved comparison directory")
	}
	write := func(path string, value any) {
		t.Helper()
		b, err := json.MarshalIndent(value, "", "  ")
		if err != nil || os.WriteFile(path, append(b, '\n'), 0600) != nil {
			t.Fatal("cannot write", path)
		}
	}
	var documents struct {
		Documents []comparisonDocument `json:"documents"`
	}
	var runs []map[string]any
	if readJSON(filepath.Join(dir, "documents.json"), &documents) != nil || readJSON(filepath.Join(dir, "runs.json"), &runs) != nil {
		t.Fatal("saved comparison config or runs unavailable")
	}
	checks := map[string]string{}
	for _, doc := range documents.Documents {
		checks[doc.ProductID] = doc.Checks
	}
	for _, record := range runs {
		runDir, product := fromRepo(record["run_dir"].(string)), record["product_id"].(string)
		if message, ok := record["error"].(string); ok {
			switch message {
			case "provider output is not a strict finding envelope", "invalid finding envelope", "missing finding field":
				record["outcome"] = "malformed_output"
			}
		}
		switch record["outcome"] {
		case "ok":
			var result ExtractionResult
			if checks[product] == "meronem" && readJSON(filepath.Join(runDir, "result.json"), &result) == nil {
				results, passed := meronemChecks(result.Output)
				record["source_checks"], record["source_checks_passed"], record["source_checks_total"] = results, passed, len(results)
			}
		case "invalid_output", "malformed_output":
			var input SourceInput
			response, err := os.ReadFile(filepath.Join(runDir, "provider-response.json"))
			if err != nil || readJSON(filepath.Join(dir, "sources", product+".json"), &input) != nil {
				t.Fatal("saved response or source unavailable for", runDir)
			}
			applyDiagnostic(record, runDir, response, input, checks[product], write)
		}
		var input SourceInput
		if readJSON(filepath.Join(dir, "sources", product+".json"), &input) != nil {
			t.Fatal("saved source unavailable for", runDir)
		}
		applyV2(record, runDir, input, checks[product], write)
		delete(record, "language")
		if response, err := os.ReadFile(filepath.Join(runDir, "provider-response.json")); err == nil {
			if language := analyzeLanguage(response, input); language != nil {
				record["language"] = language
			}
		}
		record["scoring_version"] = 4
		write(filepath.Join(runDir, "summary.json"), record)
	}
	write(filepath.Join(dir, "runs.json"), runs)
}

func TestDraftCandidatesFromMeronemFixture(t *testing.T) {
	input := SourceInput{Context: domain.Context{Product: "Meronem 1 g", Route: "intravenous", Form: "powder", Indication: "pneumonia"},
		Passages: []SourcePassage{{ID: "p1", Section: "4.2", Text: "26-50 jedna dawka jednostkowa co 12 godzin\n<10 pół dawki jednostkowej co 24 godziny"}}}
	out := ExtractionOutput{Findings: []ExtractionFinding{
		{Summary: "26-50", Unresolved: []string{"boundary inclusivity"}, Facts: []ExtractionFact{
			{Field: "lower_value", Value: "26", ChunkID: "p1", Quote: "26-50"}, {Field: "upper_value", Value: "50", ChunkID: "p1", Quote: "26-50"},
			{Field: "dose_text", Value: "jedna dawka jednostkowa", ChunkID: "p1", Quote: "jedna dawka jednostkowa"},
			{Field: "interval_value", Value: "12", ChunkID: "p1", Quote: "co 12 godzin"}, {Field: "interval_unit", Value: "godzin", ChunkID: "p1", Quote: "co 12 godzin"},
			{Field: "dependency", Value: "500 mg lub 1 g", ChunkID: "p1", Quote: "jedna dawka jednostkowa"}}},
		{Summary: "<10", Facts: []ExtractionFact{
			{Field: "upper_operator", Value: "<", ChunkID: "p1", Quote: "<10"}, {Field: "upper_value", Value: "10", ChunkID: "p1", Quote: "<10"},
			{Field: "method", Value: "Cockcroft-Gault", ChunkID: "p1", Quote: "<10"},
			{Field: "interval_value", Value: "24", ChunkID: "p1", Quote: "co 24 godziny"}}},
		{Summary: "dialysis", Facts: []ExtractionFact{{Field: "dialysis", Value: "po hemodializie", ChunkID: "p1", Quote: "pół dawki"}}},
	}}
	drafts, summary := draftCandidates(out, input)
	if summary.Findings != 3 || summary.Banded != 2 || summary.NonBanded != 1 || summary.Formable != 2 || summary.ApprovalBlocked != 2 {
		t.Fatalf("unexpected formation summary: %+v", summary)
	}
	first := drafts[0]
	if first.Rule.Status != "PENDING" || first.Rule.DoseText != "jedna dawka jednostkowa" || first.Interval != "12 godzin" ||
		first.Rule.Range.Lower != 26 || *first.Rule.Range.Upper != 50 || first.Rule.Citation.Section != "4.2" ||
		len(first.Rule.Conditions.Unmodeled) != 2 || len(first.HumanDecisions) != 4 {
		t.Fatalf("unexpected printed-range draft: %+v", first)
	}
	second := drafts[1]
	if second.Rule.Range.Lower != 0 || !second.Rule.Range.LowerInclusive || second.Rule.Range.UpperInclusive ||
		second.ProposedMetric != string(domain.CrCl) || len(second.HumanDecisions) != 2 || !second.Formable {
		t.Fatalf("unexpected upper-bound draft: %+v", second)
	}
	if drafts[2].Formable || drafts[2].Kind != "non_banded" {
		t.Fatalf("dialysis-only finding must stay non-executable: %+v", drafts[2])
	}
}

// Offline: the committed experiment config parses and every pinned document
// yields a section 4.2 within the input budget before any paid request.
func TestComparisonDocumentsLoad(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("Poppler is not installed")
	}
	dir := filepath.Clean("../../../experiments/modal-comparison")
	_, documents, err := loadComparison(filepath.Join(dir, "models.example.json"), filepath.Join(dir, "documents.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range documents {
		input, err := pinnedSource(t.Context(), filepath.Clean("../../.."), doc.ProductID, doc.Context)
		if err != nil {
			t.Fatal(err)
		}
		prepared, err := prepareSource(input)
		if err != nil {
			t.Fatalf("%s: %v", doc.ProductID, err)
		}
		if source, _ := json.Marshal(prepared); len(source) > MaxInputBytes {
			t.Errorf("%s exceeds the extraction input budget", doc.ProductID)
		}
	}
}

func TestDiagnoseFindingsKeepsValidFindings(t *testing.T) {
	input, fixtureOutput := fixture()
	var content map[string]any
	if err := json.Unmarshal(providerFixture(t, input, fixtureOutput), &content); err != nil {
		t.Fatal(err)
	}
	valid := content["findings"].([]any)[0].(map[string]any)
	var unprinted map[string]any
	raw, _ := json.Marshal(valid)
	_ = json.Unmarshal(raw, &unprinted)
	unprinted["band"].(map[string]any)["upper_operator"] = "<="
	content["findings"] = []any{valid, unprinted}
	answer, _ := json.Marshal(content)
	response, _ := json.Marshal(nvidiaResponse(answer))

	diagnostic, kept, ok := diagnoseFindings(response, input)
	if !ok || diagnostic["findings"] != 2 || diagnostic["valid_findings"] != 1 || len(kept.Findings) != 1 {
		t.Fatalf("unexpected diagnostic: %v", diagnostic)
	}
	failures := diagnostic["failures"].([]map[string]any)
	if len(failures) != 1 || failures[0]["finding"] != 2 || failures[0]["error"] != "unsupported renal band" {
		t.Fatalf("unexpected failures: %v", failures)
	}
	truncated, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": "length", "message": map[string]any{"content": "{"}}}})
	if _, _, ok := diagnoseFindings(truncated, input); ok {
		t.Fatal("a truncated answer must not be diagnosed")
	}
}

func TestSavedAnswerReadsBothWireFormats(t *testing.T) {
	cases := []struct {
		raw, content, finish string
	}{
		{`{"choices":[{"finish_reason":"stop","message":{"content":"{}"}}]}`, "{}", "stop"},
		{`{"choices":[{"finish_reason":"length","message":{"content":""}}]}`, "", "length"},
		{`{"status":"completed","output":[{"type":"reasoning"},{"type":"message","role":"assistant","content":[{"type":"output_text","text":"{\"findings\":[]}"}]}]}`, `{"findings":[]}`, "stop"},
		{`{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[]}`, "", "length"},
	}
	for _, c := range cases {
		content, finish, ok := savedAnswer([]byte(c.raw))
		if !ok || content != c.content || finish != c.finish {
			t.Errorf("%s: got %q %q %v", c.raw, content, finish, ok)
		}
	}
	if _, _, ok := savedAnswer([]byte(`{"status":"failed"}`)); ok {
		t.Error("a failed response must not count as an answer")
	}
	truncated := &captureLiveResponse{status: 200, body: []byte(cases[3].raw)}
	if got := outcome(fmt.Errorf("provider incomplete or invalid response"), truncated); got != "truncated" {
		t.Errorf("an OpenAI response cut at max_output_tokens must be truncated, got %s", got)
	}
}
