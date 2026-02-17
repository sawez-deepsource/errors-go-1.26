package features

import (
	"encoding/json"
	"fmt"
	"time"
)

// ============================================================
// Go 1.26 Feature: new(expression) — creates pointer to value
// This file uses Go 1.26-only syntax to test parser compatibility
// ============================================================

type Person struct {
	Name string `json:"name"`
	Age  *int   `json:"age"`
}

// new(expression) with literal values
func NewInt(v int) *int {
	return new(v)
}

func NewString(s string) *string {
	return new(s)
}

func NewBool(b bool) *bool {
	return new(b)
}

// new(expression) with computed value
func PersonJSON(name string, born time.Time) ([]byte, error) {
	return json.Marshal(Person{
		Name: name,
		Age:  new(yearsSince(born)),
	})
}

func yearsSince(t time.Time) int {
	return int(time.Since(t).Hours() / 8760)
}

// new(expression) with struct literal
func NewPersonDirect() *Person {
	return new(Person{Name: "Alice", Age: new(30)})
}

// new(expression) for optional config fields
type Config struct {
	Debug   *bool   `json:"debug"`
	Timeout *int    `json:"timeout"`
}

func DefaultConfig() *Config {
	return &Config{
		Debug:   new(false),
		Timeout: new(30),
	}
}

// -------------------------------------------------------
// ISSUES in Go 1.26 new(expression) context
// -------------------------------------------------------

// GO-W6001: string(int) gives character, not digit string
func NewStringFromInt(n int) *string {
	s := string(n) // BAD: string(65) = "A", not "65"
	return new(s)
}

// SCC-SA1004: Suspiciously small time.Sleep
func NewWithDelay(v int) *int {
	time.Sleep(5) // BAD: 5 nanoseconds
	return new(v)
}

// SCC / GO-W: fmt.Sprintf inside fmt.Errorf
func ValidateAge(age int) (*int, error) {
	if age < 0 {
		return nil, fmt.Errorf(fmt.Sprintf("invalid age: %d", age)) // BAD
	}
	return new(age), nil
}
