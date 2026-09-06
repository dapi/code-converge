// Package agent defines the provider-neutral workflow contract.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/dapi/code-converge/internal/repository"
)

type Agent interface {
	Review(context.Context) (ReviewResult, error)
	FixFindings(context.Context, string) error
	FixCI(context.Context) error
}

type Counts struct{ Critical, High, Medium, Low, Unknown int }

func (c Counts) Total() int { return c.Critical + c.High + c.Medium + c.Low + c.Unknown }

type ReviewResult struct {
	Clean, ScopeEmpty bool
	Counts            Counts
	Report            string
	Scope             repository.ReviewTarget
}

type structuredReview struct {
	Findings               *[]structuredFinding `json:"findings"`
	OverallCorrectness     *string              `json:"overall_correctness"`
	OverallExplanation     *string              `json:"overall_explanation"`
	OverallConfidenceScore *float64             `json:"overall_confidence_score"`
}
type structuredFinding struct {
	Title           *string                 `json:"title"`
	Body            *string                 `json:"body"`
	ConfidenceScore *float64                `json:"confidence_score"`
	Priority        *int                    `json:"priority"`
	CodeLocation    *structuredCodeLocation `json:"code_location"`
}
type structuredCodeLocation struct {
	AbsoluteFilePath *string              `json:"absolute_file_path"`
	LineRange        *structuredLineRange `json:"line_range"`
}
type structuredLineRange struct {
	Start *int `json:"start"`
	End   *int `json:"end"`
}

// ParseStructuredReview accepts only the exact Code-Converge findings schema.
func ParseStructuredReview(data []byte) (ReviewResult, error) {
	if err := RejectDuplicateJSONKeys(data); err != nil {
		return ReviewResult{}, fmt.Errorf("parse structured review response: %w", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return ReviewResult{}, fmt.Errorf("parse structured review response: %w", err)
	}
	if err := exactKeys(raw, "findings", "overall_correctness", "overall_explanation", "overall_confidence_score"); err != nil {
		return ReviewResult{}, fmt.Errorf("parse structured review response: %w", err)
	}
	if err := validateStructuredReviewKeys(raw); err != nil {
		return ReviewResult{}, fmt.Errorf("parse structured review response: %w", err)
	}
	var response structuredReview
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&response); err != nil {
		return ReviewResult{}, fmt.Errorf("parse structured review response: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return ReviewResult{}, errors.New("structured review response contains trailing data")
	}
	if response.Findings == nil || response.OverallCorrectness == nil || response.OverallExplanation == nil || response.OverallConfidenceScore == nil {
		return ReviewResult{}, errors.New("structured review response is incomplete")
	}
	var counts Counts
	for _, f := range *response.Findings {
		if f.Title == nil || f.Body == nil || f.ConfidenceScore == nil || f.Priority == nil || f.CodeLocation == nil || f.CodeLocation.AbsoluteFilePath == nil || f.CodeLocation.LineRange == nil || f.CodeLocation.LineRange.Start == nil || f.CodeLocation.LineRange.End == nil {
			return ReviewResult{}, errors.New("structured review response contains an incomplete finding")
		}
		if *f.Priority < 0 || *f.Priority > 3 {
			return ReviewResult{}, errors.New("structured review response contains an invalid finding priority")
		}
		switch *f.Priority {
		case 0:
			counts.Critical++
		case 1:
			counts.High++
		case 2:
			counts.Medium++
		case 3:
			counts.Low++
		}
	}
	if len(*response.Findings) == 0 {
		return ReviewResult{Clean: true}, nil
	}
	return ReviewResult{Counts: counts}, nil
}
func validateStructuredReviewKeys(response map[string]json.RawMessage) error {
	var findings []json.RawMessage
	if err := json.Unmarshal(response["findings"], &findings); err != nil {
		return fmt.Errorf("structured review response findings: %w", err)
	}
	for _, rawFinding := range findings {
		var finding map[string]json.RawMessage
		if err := json.Unmarshal(rawFinding, &finding); err != nil {
			return fmt.Errorf("structured review response finding: %w", err)
		}
		if err := exactKeys(finding, "title", "body", "confidence_score", "priority", "code_location"); err != nil {
			return fmt.Errorf("structured review response finding: %w", err)
		}
		var location map[string]json.RawMessage
		if err := json.Unmarshal(finding["code_location"], &location); err != nil {
			return fmt.Errorf("structured review response code location: %w", err)
		}
		if err := exactKeys(location, "absolute_file_path", "line_range"); err != nil {
			return fmt.Errorf("structured review response code location: %w", err)
		}
		var lineRange map[string]json.RawMessage
		if err := json.Unmarshal(location["line_range"], &lineRange); err != nil {
			return fmt.Errorf("structured review response line range: %w", err)
		}
		if err := exactKeys(lineRange, "start", "end"); err != nil {
			return fmt.Errorf("structured review response line range: %w", err)
		}
	}
	return nil
}

func exactKeys(object map[string]json.RawMessage, names ...string) error {
	if len(object) != len(names) {
		return errors.New("structured review response contains unknown or missing fields")
	}
	for _, n := range names {
		if _, ok := object[n]; !ok {
			return errors.New("structured review response contains unknown or missing fields")
		}
	}
	return nil
}
func RejectDuplicateJSONKeys(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	if err := scan(d); err != nil {
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.New("structured review response contains trailing data")
	}
	return nil
}
func scan(d *json.Decoder) error {
	t, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]struct{}{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return err
			}
			n, ok := k.(string)
			if !ok {
				return errors.New("JSON contains an invalid object key")
			}
			if _, dup := seen[n]; dup {
				return fmt.Errorf("JSON contains duplicate field %q", n)
			}
			seen[n] = struct{}{}
			if err := scan(d); err != nil {
				return err
			}
		}
		end, err := d.Token()
		if err != nil || end != json.Delim('}') {
			return errors.New("JSON contains an unclosed object")
		}
	case '[':
		for d.More() {
			if err := scan(d); err != nil {
				return err
			}
		}
		end, err := d.Token()
		if err != nil || end != json.Delim(']') {
			return errors.New("JSON contains an unclosed array")
		}
	default:
		return errors.New("JSON contains an unexpected delimiter")
	}
	return nil
}
