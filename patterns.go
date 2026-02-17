package go126demo

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"sync/atomic"
	"time"
)

// ============================================================
// Broad analyzer-detectable issue patterns
// Covers: VET, RVV, SCC-SA, CRT, GO-W series
// All using Go 1.26 compatible code
// ============================================================

// -------------------------------------------------------
// VET-V0007: Unkeyed composite literals
// -------------------------------------------------------

type Point struct {
	X int
	Y int
	Z int
}

func MakePoint() Point {
	return Point{1, 2, 3} // BAD: unkeyed composite literal
}

// -------------------------------------------------------
// VET-V0008: Mutex copied by value
// -------------------------------------------------------

type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func CopyMutex() {
	original := SafeCounter{}
	original.mu.Lock()
	copied := original // BAD: copies the locked mutex
	copied.mu.Unlock()
	original.mu.Unlock()
}

// -------------------------------------------------------
// VET-V0003: Incorrect usage of sync/atomic
// -------------------------------------------------------

func BadAtomic() {
	var x int64
	x = atomic.AddInt64(&x, 1) // BAD: direct assignment of atomic result to same var
}

// -------------------------------------------------------
// RVV-A0002: context.Context should be the first parameter
// -------------------------------------------------------

func BadContextParam(name string, ctx context.Context) error { // BAD: ctx not first
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		fmt.Println(name)
		return nil
	}
}

// GOOD: context as first parameter
func GoodContextParam(ctx context.Context, name string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		fmt.Println(name)
		return nil
	}
}

// -------------------------------------------------------
// SCC-SA1000: Invalid regular expression
// -------------------------------------------------------

func BadRegexp() *regexp.Regexp {
	return regexp.MustCompile(`[invalid`) // BAD: unclosed bracket — panics at runtime
}

// -------------------------------------------------------
// SCC-SA1002: Invalid time.Parse layout
// -------------------------------------------------------

func BadTimeParse(s string) (time.Time, error) {
	return time.Parse("2006-1-2 3:4:5", s) // BAD: ambiguous layout format
}

// -------------------------------------------------------
// SCC-SA1004: Suspiciously small time.Sleep argument
// -------------------------------------------------------

func TinyDelay() {
	time.Sleep(100) // BAD: 100 nanoseconds, likely meant 100*time.Millisecond
}

// -------------------------------------------------------
// GO-W: Goroutine leak — channel never read
// -------------------------------------------------------

func LeakyGoroutine() error {
	ch := make(chan int)
	go func() {
		ch <- 42 // BAD: goroutine blocks forever if nobody reads
	}()
	return fmt.Errorf("returning without reading from channel")
}

// -------------------------------------------------------
// GO-W: Defer in loop (defers accumulate until function returns)
// -------------------------------------------------------

func DeferInLoop(items []string) {
	for _, item := range items {
		defer fmt.Println(item) // BAD: all defers stack up until function returns
	}
}

// -------------------------------------------------------
// GO-W / SCC: interface{} instead of 'any' (Go 1.18+ style)
// -------------------------------------------------------

func AcceptAnything(v interface{}) string { // BAD: use 'any' instead of interface{}
	return fmt.Sprintf("%v", v)
}

// GOOD: Modern style
func AcceptAnythingModern(v any) string {
	return fmt.Sprintf("%v", v)
}

// -------------------------------------------------------
// GO-W: Naked returns in non-trivial function
// -------------------------------------------------------

func NakedReturn(x, y int) (result int, err error) {
	if x < 0 {
		err = fmt.Errorf("x must be non-negative")
		return // BAD: naked return — hard to read
	}
	result = x + y
	return // BAD: naked return
}

// -------------------------------------------------------
// GO-W / SCC: Deeply nested if (cyclomatic complexity)
// -------------------------------------------------------

func DeeplyNested(a, b, c, d int) string {
	if a > 0 {
		if b > 0 {
			if c > 0 {
				if d > 0 {
					return "all positive"
				}
				return "d not positive"
			}
			return "c not positive"
		}
		return "b not positive"
	}
	return "a not positive"
}

// -------------------------------------------------------
// CRT-A0001: Shadowing builtins
// -------------------------------------------------------

func ShadowBuiltins() {
	len := 42           // BAD: shadows builtin len
	cap := 100          // BAD: shadows builtin cap
	copy := "duplicate" // BAD: shadows builtin copy
	fmt.Println(len, cap, copy)
}

// -------------------------------------------------------
// CRT-A0003: Empty fallthrough in switch
// -------------------------------------------------------

func EmptyFallthrough(x int) string {
	switch {
	case x < 0:
		fallthrough // BAD: empty fallthrough, merge cases instead
	case x == 0:
		return "non-positive"
	default:
		return "positive"
	}
}

// -------------------------------------------------------
// CRT-D0003: Impossible condition (always false / always true)
// -------------------------------------------------------

func ImpossibleCondition(x int) bool {
	if x < -100 && x > 100 { // BAD: impossible — can't be both < -100 and > 100
		return true
	}
	return false
}

// -------------------------------------------------------
// CRT-P0001: Multiple appends that can be combined
// -------------------------------------------------------

func MultipleAppends() []string {
	var items []string
	items = append(items, "alpha")   // BAD: can combine into single append
	items = append(items, "beta")    // BAD
	items = append(items, "gamma")   // BAD
	items = append(items, "delta")   // BAD
	return items
}

// -------------------------------------------------------
// GO-W1021: Suspicious map literal key (trailing whitespace)
// -------------------------------------------------------

func SuspiciousMapKeys() map[string]int {
	return map[string]int{
		"foo":  1,
		"bar ": 2, // BAD: trailing space in key — likely unintentional
		"baz":  3,
	}
}

// -------------------------------------------------------
// RVV-B0001: Confusing naming — same name, different capitalization
// -------------------------------------------------------

type ConfusingNaming struct {
	name string // BAD: 'name' and 'Name' in same struct
	Name string
}

// -------------------------------------------------------
// GO-W / SCC-SA9003: Empty branch
// -------------------------------------------------------

func EmptyBranch(x int) {
	if x > 0 {
		// BAD: empty branch — does nothing
	} else {
		fmt.Println("non-positive")
	}
}

// -------------------------------------------------------
// VET: Printf format mismatch
// -------------------------------------------------------

func BadPrintf() {
	x := "hello"
	fmt.Printf("%d", x) // BAD: %d format for string value
}

// -------------------------------------------------------
// GO-W / SCC: Range over int — Go 1.22+ pattern (valid in 1.26)
// Combined with wasteful allocation inside loop
// -------------------------------------------------------

func RangeOverInt() {
	for range 10 {
		_ = make([]byte, 1024) // BAD: allocation in loop, result unused
	}
}

// -------------------------------------------------------
// SCC-SA2001: Empty critical section (lock with no work)
// -------------------------------------------------------

func EmptyLockSection() {
	var mu sync.Mutex
	mu.Lock()
	mu.Unlock() // BAD: empty critical section — locked then immediately unlocked
}

// -------------------------------------------------------
// GO-W / SCC: Waitgroup Add inside goroutine (race condition)
// -------------------------------------------------------

func BadWaitGroup() {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		go func(n int) {
			wg.Add(1) // BAD: Add should be called BEFORE the goroutine
			defer wg.Done()
			fmt.Println(n)
		}(i)
	}
	wg.Wait()
}
