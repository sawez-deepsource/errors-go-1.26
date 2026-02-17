package go126demo

import (
	"encoding/json"
	"fmt"
	"time"
)

// ============================================================
// Go 1.26 Feature: new(expression) — creates pointer to value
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

// GOOD: new(expression) with literal values
func NewInt(v int) *int {
	return new(v)
}

func NewString(s string) *string {
	return new(s)
}

func NewBool(b bool) *bool {
	return new(b)
}

// GOOD: new(expression) with computed value
func PersonJSON(name string, born time.Time) ([]byte, error) {
	return json.Marshal(Person{
		Name: name,
		Age:  new(yearsSince(born)),
	})
}

func yearsSince(t time.Time) int {
	return int(time.Since(t).Hours() / 8760)
}

// GOOD: new(expression) with struct literal
func NewPersonDirect() *Person {
	return new(Person{Name: "Alice", Age: new(30)})
}

// GOOD: new(expression) for optional config fields
func DefaultConfig() *Config {
	return &Config{
		Debug:   new(false),
		Timeout: new(30),
		Label:   new("default"),
	}
}

// -------------------------------------------------------
// ISSUES: Bugs planted in new(expression) context
// -------------------------------------------------------

// GO-W1029 / SCC: Unused parameter 'unused'
func NewIntIgnored(v int, unused string) *int {
	return new(v)
}

// GSC-G104 / GO-W: Error return value ignored with _ (discarded error)
func PersonJSONBad(name string, born time.Time) []byte {
	data, _ := json.Marshal(Person{
		Name: name,
		Age:  new(yearsSince(born)),
	})
	return data
}

// CRT-A0001: Shadowing builtin 'len'
func NewSliceBad() *[]int {
	len := 10
	s := make([]int, len)
	return new(s)
}

// GO-W6001 / SCC-SA1019: string(int) gives character, not digit string
func NewStringFromInt(n int) *string {
	s := string(n) // BAD: string(65) = "A", not "65"
	return new(s)
}

// SCC-SA1004: Suspiciously small untyped constant in time.Sleep
func NewWithDelay(v int) *int {
	time.Sleep(5) // BAD: sleeps 5 nanoseconds, not 5 seconds
	return new(v)
}

// GO-W5008: Integer division of literals results in zero
func NewFraction() *float64 {
	val := float64(2 / 3) // BAD: 2/3 = 0 in integer division
	return new(val)
}

// SCC-SA1006: Identical expressions on both sides of boolean operator
func NewConditional(x int) *bool {
	result := x > 0 || x > 0 // BAD: duplicate condition
	return new(result)
}

// VET-V0002: Useless self-assignment
func NewPersonCopy(p Person) *Person {
	p.Name = p.Name // BAD: useless self-assignment
	return new(p)
}

// fmt.Sprintf inside fmt.Errorf (GO-W / SCC)
func ValidateAge(age int) (*int, error) {
	if age < 0 {
		return nil, fmt.Errorf(fmt.Sprintf("invalid age: %d", age)) // BAD: unnecessary Sprintf
	}
	return new(age), nil
}
