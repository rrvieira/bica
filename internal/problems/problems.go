// Package problems collects what is missing or invalid in what a client
// sent, by field, so that the client can fix all of it at once: the web
// page shows them by their fields, and a populator, possibly an LLM agent,
// reads where each is.
package problems

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Problems tells what is missing or invalid, by field. Fields are named by
// their JSON path, e.g. "items[2].author.handle", and the messages are
// meant to be read as they are.
type Problems map[string]string

func (p Problems) Error() string {
	var b strings.Builder
	b.WriteString("invalid")
	for i, field := range slices.Sorted(maps.Keys(p)) {
		sep := "; "
		if i == 0 {
			sep = ": "
		}
		fmt.Fprintf(&b, "%s%s: %s", sep, field, p[field])
	}
	return b.String()
}

// Add records a problem of field, unless it has one already.
func (p Problems) Add(field, msg string) {
	if _, ok := p[field]; !ok {
		p[field] = msg
	}
}

// Err returns p as an error, or nil when there are none.
func (p Problems) Err() error {
	if len(p) == 0 {
		return nil
	}
	return p
}

// As returns the Problems err holds, if any.
func As(err error) (Problems, bool) {
	return errors.AsType[Problems](err)
}
