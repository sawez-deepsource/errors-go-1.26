package go126demo

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// ============================================================
// Standard library patterns (standard Go syntax)
// Go 1.26 features (errors.AsType, Buffer.Peek, reflect iterators)
// are in features/ subpackage
// ============================================================

type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found", e.Resource)
}

type PermissionError struct {
	User string
}

func (e *PermissionError) Error() string {
	return fmt.Sprintf("permission denied for user %s", e.User)
}

// Standard errors.As pattern (pre-1.26 style)
func HandleErrorOld(err error) string {
	var nf *NotFoundError
	if errors.As(err, &nf) {
		return fmt.Sprintf("Not found: %s", nf.Resource)
	}
	var pe *PermissionError
	if errors.As(err, &pe) {
		return fmt.Sprintf("Permission denied: %s", pe.User)
	}
	return "unknown"
}

func ReadAllDemo(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}

// -------------------------------------------------------
// ISSUES: Bugs for analyzer detection
// -------------------------------------------------------

// GO-W / SCC: Resource leak — file opened without Close
func ReadFileBad(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	// BAD: missing defer f.Close()
	return io.ReadAll(f)
}

// GOOD: Proper file handling for comparison
func ReadFileGood(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// SCC-SA1017 / GO-W: strings.ToLower comparison instead of EqualFold
func BadStringCompare(a, b string) bool {
	return strings.ToLower(a) == strings.ToLower(b) // BAD: use strings.EqualFold
}

// GOOD: Using strings.EqualFold
func GoodStringCompare(a, b string) bool {
	return strings.EqualFold(a, b)
}

// GO-W: Empty error check branch (no-op)
func BadErrorHandling(err error) {
	if err != nil {
		// BAD: empty branch — error swallowed silently
	}
}

// GO-W / SCC-SA5011: Nil check AFTER dereference
func BadNilCheck(p *Person) string {
	name := p.Name // BAD: dereference before nil check
	if p == nil {
		return ""
	}
	return name
}

// GO-W5010: url.URL.Query() returns a copy — mutations are lost
func BadURLQuery(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	u.Query().Add("utm_source", "go126") // BAD: modifying a copy, not the actual URL
	return u.String()
}

// GO-W1008: Using strings.Index to cut a string (use strings.Cut)
func SplitEmail(email string) (string, string) {
	idx := strings.Index(email, "@")
	if idx < 0 {
		return email, ""
	}
	return email[:idx], email[idx+1:] // BAD: use strings.Cut instead
}

// GO-W5004: Invalid bitSize argument in strconv
func ParseBadFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 16) // BAD: bitSize should be 32 or 64
	return v
}

// GO-W6007: Checking impossible return from len (len is never < 0)
func HasElements(s []int) bool {
	if len(s) < 0 { // BAD: impossible, len() is never negative
		return false
	}
	return len(s) > 0
}

// GO-W1022: Type assertion to the interface's own type (useless)
func UselessTypeAssert(err error) string {
	e := err.(error) // BAD: asserting error to error
	return e.Error()
}

// RVV-A0001: Expression always evaluates to the same value
func AlwaysFalse(f float64) bool {
	return f != f // BAD: always false for non-NaN
}

// SCC-SA1008 / GO-W: Printf with dynamic format string
func DynamicPrintf(userInput string) {
	fmt.Printf(userInput) // BAD: user input as format string
}
