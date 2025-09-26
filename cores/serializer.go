package cores

import (
	"encoding/json"
	"time"
)

func (e *Error) ToJSON() ([]byte, error) {
	if e == nil {
		return []byte("null"), nil
	}
	type dump struct {
		Code      string         `json:"code"`
		Message   string         `json:"message"`
		Cause     string         `json:"cause,omitempty"`
		Metadata  map[string]any `json:"metadata,omitempty"`
		Stack     []string       `json:"stack,omitempty"`
		Retryable bool           `json:"retryable"`
		Time      string         `json:"time"`
	}
	d := dump{Code: string(e.Code), Message: e.Message, Metadata: e.Metadata, Stack: e.Stack, Retryable: e.Retryable, Time: e.Time.Format(time.RFC3339)}
	if e.Cause != nil {
		d.Cause = e.Cause.Error()
	}
	return json.Marshal(d)
}

func FromError(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e
	}
	return New(err.Error())
}
