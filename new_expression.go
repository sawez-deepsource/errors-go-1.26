package go126demo

import (
	"encoding/json"
	"fmt"
	"time"
)

// ============================================================
// Pointer creation patterns (Go 1.26 adds new(expression),
// but this file uses standard syntax for analyzer compatibility)
// ============================================================

type Person struct {
	Name string `json:"name"`
	Age  *int   `json:"age"`
}

type Config struct {
	Debug   *bool   `json:"debug"`
	Timeout *int    `json:"timeout"`
	Label   *string `json:"label"`
}

func intPtr(v int) *int          { return &v }
func strPtr(v string) *string    { return &v }
func boolPtr(v bool) *bool       { return &v }

func NewInt(v int) *int       { return intPtr(v) }
func NewString(s string) *string { return strPtr(s) }
func NewBool(b bool) *bool    { return boolPtr(b) }

func PersonJSON(name string, born time.Time) ([]byte, error) {
	age := yearsSince(born)
	return json.Marshal(Person{
		Name: name,
		Age:  &age,
	})
}

func yearsSince(t time.Time) int {
	return int(time.Since(t).Hours() / 8760)
}

func NewPersonDirect() *Person {
	age := 30
	return &Person{Name: "Alice", Age: &age}
}

func DefaultConfig() *Config {
	return &Config{
		Debug:   boolPtr(false),
		Timeout: intPtr(30),
		Label:   strPtr("default"),
	}
}

// -------------------------------------------------------
// ISSUES: Bugs for analyzer detection
// -------------------------------------------------------

// GO-W1029 / SCC: Unused parameter 'unused'
func NewIntIgnored(v int, unused string) *int {
	return intPtr(v)
}

// GSC-G104 / GO-W: Error return value ignored with _
func PersonJSONBad(name string, born time.Time) []byte {
	age := yearsSince(born)
	data, _ := json.Marshal(Person{
		Name: name,
		Age:  &age,
	})
	return data
}

// CRT-A0001: Shadowing builtin 'len'
func NewSliceBad() *[]int {
	len := 10
	s := make([]int, len)
	return &s
}

// GO-W6001: string(int) gives character, not digit string
func NewStringFromInt(n int) *string {
	s := string(n) // BAD: string(65) = "A", not "65"
	return &s
}

// SCC-SA1004: Suspiciously small untyped constant in time.Sleep
func NewWithDelay(v int) *int {
	time.Sleep(5) // BAD: sleeps 5 nanoseconds, not 5 seconds
	return intPtr(v)
}

// GO-W5008: Integer division of literals results in zero
func NewFraction() *float64 {
	val := float64(2 / 3) // BAD: 2/3 = 0 in integer division
	return &val
}

// SCC-SA1006: Identical expressions on both sides of boolean operator
func NewConditional(x int) *bool {
	result := x > 0 || x > 0 // BAD: duplicate condition
	return &result
}

// VET-V0002: Useless self-assignment
func NewPersonCopy(p Person) *Person {
	p.Name = p.Name // BAD: useless self-assignment
	return &p
}

// SCC / GO-W: fmt.Sprintf inside fmt.Errorf (redundant wrapping)
func ValidateAge(age int) (*int, error) {
	if age < 0 {
		return nil, fmt.Errorf(fmt.Sprintf("invalid age: %d", age)) // BAD: unnecessary Sprintf
	}
	return intPtr(age), nil
}
