package copyvariants

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// ReadBrief decodes and validates exactly one JSON object from r.
func ReadBrief(r io.Reader) (Brief, error) {
	if r == nil {
		return Brief{}, fmt.Errorf("%w: brief input reader must not be nil", ErrInvalidBrief)
	}

	decoder := json.NewDecoder(r)
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return Brief{}, fmt.Errorf("%w: brief must be one valid JSON object", ErrInvalidBrief)
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return Brief{}, fmt.Errorf("%w: brief must contain exactly one JSON object", ErrInvalidBrief)
	}

	object := bytes.TrimSpace(raw)
	if len(object) == 0 || object[0] != '{' {
		return Brief{}, fmt.Errorf("%w: brief must be a JSON object", ErrInvalidBrief)
	}

	strictDecoder := json.NewDecoder(bytes.NewReader(object))
	strictDecoder.DisallowUnknownFields()
	var brief Brief
	if err := strictDecoder.Decode(&brief); err != nil {
		return Brief{}, fmt.Errorf("%w: brief object must use known fields with valid types", ErrInvalidBrief)
	}
	if err := ValidateBrief(brief); err != nil {
		return Brief{}, err
	}
	return brief, nil
}
