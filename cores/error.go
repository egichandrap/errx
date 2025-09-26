package cores

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Code alias for application-level codes
type Code string

const CodeUnknown Code = "UNKNOWN"

// Error is the canonical structured error used across services.
type Error struct {
	Code      Code           `json:"code"`
	Message   string         `json:"message"`
	Cause     error          `json:"-"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Stack     []string       `json:"stack,omitempty"`
	Retryable bool           `json:"retryable"`
	Time      time.Time      `json:"time"`
	mu        sync.RWMutex   `json:"-"`
}

var _ error = (*Error)(nil)

func New(message string, opts ...Option) *Error {
	e := &Error{Message: message, Code: CodeUnknown, Time: time.Now().UTC()}
	applyOpts(e, opts...)
	if len(e.Stack) == 0 {
		e.Stack = capture(3)
	}
	return e
}

func Wrap(err error, message string, opts ...Option) *Error {
	if err == nil {
		return New(message, opts...)
	}
	if e, ok := err.(*Error); ok {
		ne := &Error{Code: e.Code, Message: message, Cause: e, Metadata: clone(e.Metadata), Stack: capture(3), Time: time.Now().UTC()}
		applyOpts(ne, opts...)
		return ne
	}
	ne := &Error{Code: CodeUnknown, Message: message, Cause: err, Stack: capture(3), Time: time.Now().UTC()}
	applyOpts(ne, opts...)
	return ne
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
}

func (e *Error) Unwrap() error { return e.Cause }

// Options
type Option func(*Error)

func WithCode(c Code) Option { return func(e *Error) { e.Code = c } }
func WithMeta(k string, v any) Option {
	return func(e *Error) {
		if e.Metadata == nil {
			e.Metadata = map[string]any{}
		}
		e.Metadata[k] = v
	}
}
func WithMetadata(m map[string]any) Option {
	return func(e *Error) {
		if e.Metadata == nil {
			e.Metadata = map[string]any{}
		}
		for k, v := range m {
			e.Metadata[k] = v
		}
	}
}
func WithRetryable() Option       { return func(e *Error) { e.Retryable = true } }
func WithStack(s []string) Option { return func(e *Error) { e.Stack = s } }

func applyOpts(e *Error, opts ...Option) {
	for _, o := range opts {
		o(e)
	}
}

func clone(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func capture(skip int) []string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	out := []string{}
	for {
		fr, more := frames.Next()
		out = append(out, fmt.Sprintf("%s:%d %s", fr.File, fr.Line, fr.Function))
		if !more {
			break
		}
	}
	return out
}

// IsRetryable walks the chain to find retryable flag
func IsRetryable(err error) bool {
	for err != nil {
		if e, ok := err.(*Error); ok {
			if e.Retryable {
				return true
			}
			err = e.Cause
			continue
		}
		err = unwrapOnce(err)
	}
	return false
}

func unwrapOnce(err error) error {
	type unw interface{ Unwrap() error }
	if u, ok := err.(unw); ok {
		return u.Unwrap()
	}
	return nil
}
