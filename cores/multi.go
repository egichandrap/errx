package cores

import "strings"

// Multi aggregates multiple errors into one
type Multi struct {
	errs []error
}

func NewMulti(errs ...error) *Multi {
	m := &Multi{}
	for _, e := range errs {
		if e != nil {
			m.errs = append(m.errs, e)
		}
	}
	return m
}

func (m *Multi) Append(e error) {
	if e == nil {
		return
	}
	m.errs = append(m.errs, e)
}

func (m *Multi) Err() error {
	if m == nil || len(m.errs) == 0 {
		return nil
	}
	if len(m.errs) == 1 {
		return m.errs[0]
	}
	return m
}

func (m *Multi) Flatten() []error {
	out := make([]error, len(m.errs))
	copy(out, m.errs)
	return out
}

func (m *Multi) Error() string {
	parts := make([]string, 0, len(m.errs))
	for _, e := range m.errs {
		parts = append(parts, e.Error())
	}
	return strings.Join(parts, "; ")
}
