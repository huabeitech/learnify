// Package answers defines the JSON shared by authored questions, frozen exam
// papers and learner submissions.
package answers

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"maps"
	"slices"

	questioncontent "learnify/shared/question/content"
)

type BlankSetting struct {
	Answer       string   `json:"answer"`
	Alternatives []string `json:"alternatives"`
}

type BlankSettings map[string]BlankSetting

type Key struct {
	OptionIDs []uint64                 `json:"optionIds,omitempty"`
	Blanks    BlankSettings            `json:"blanks,omitempty"`
	Reference questioncontent.Document `json:"reference,omitempty"`
}

type Response struct {
	OptionIDs []uint64          `json:"optionIds,omitempty"`
	Blanks    map[string]string `json:"blanks,omitempty"`
	Text      *string           `json:"text,omitempty"`
}

func (r *Response) TextValue() string {
	if r == nil || r.Text == nil {
		return ""
	}
	return *r.Text
}

func (r *Response) Equal(other *Response) bool {
	if r == nil || other == nil {
		return r == other
	}
	return (r.OptionIDs == nil) == (other.OptionIDs == nil) &&
		slices.Equal(r.OptionIDs, other.OptionIDs) &&
		(r.Blanks == nil) == (other.Blanks == nil) &&
		maps.Equal(r.Blanks, other.Blanks) &&
		(r.Text == nil) == (other.Text == nil) &&
		r.TextValue() == other.TextValue()
}

func (key Key) Value() (driver.Value, error) {
	data, err := json.Marshal(key)
	return string(data), err
}

func (r *Response) Value() (driver.Value, error) {
	if r == nil {
		return nil, nil
	}
	data, err := json.Marshal(r)
	return string(data), err
}

func (r *Response) UnmarshalJSON(data []byte) error {
	type plain Response
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(r))
}

func (key *Key) UnmarshalJSON(data []byte) error {
	type plain Key
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(key))
}
