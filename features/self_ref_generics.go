package features

import "fmt"

// ============================================================
// Go 1.26 Feature: Self-Referential Generic Type Constraints
// This file uses Go 1.26-only syntax to test parser compatibility
// ============================================================

// F-bounded polymorphism — type constrains itself
type Adder[A Adder[A]] interface {
	Add(A) A
}

// Ordered constraint referencing itself
type Ordered[T Ordered[T]] interface {
	Less(T) bool
}

// Builder pattern with self-referential constraint
type Builder[B Builder[B]] interface {
	WithName(string) B
	Build() string
}

type Vec2D struct {
	X, Y float64
}

func (v Vec2D) Add(other Vec2D) Vec2D {
	return Vec2D{X: v.X + other.X, Y: v.Y + other.Y}
}

func (v Vec2D) Less(other Vec2D) bool {
	return v.X*v.X+v.Y*v.Y < other.X*other.X+other.Y*other.Y
}

// Generic function with self-referential constraint
func Sum[A Adder[A]](items ...A) A {
	var result A
	for _, item := range items {
		result = result.Add(item)
	}
	return result
}

// Generic sort with self-referential Ordered constraint
func IsSorted[T Ordered[T]](items []T) bool {
	for i := 1; i < len(items); i++ {
		if items[i].Less(items[i-1]) {
			return false
		}
	}
	return true
}

// Generic min using Ordered
func Min[T Ordered[T]](a, b T) T {
	if a.Less(b) {
		return a
	}
	return b
}

func DemoSelfRefGenerics() string {
	v1 := Vec2D{1, 2}
	v2 := Vec2D{3, 4}
	result := Sum(v1, v2)
	return fmt.Sprintf("Sum: (%f, %f)", result.X, result.Y)
}

// -------------------------------------------------------
// ISSUES in self-referential generics context
// -------------------------------------------------------

// RVV-B0006: Value receiver modifies field (modification lost)
type MutableVec struct {
	X, Y float64
}

func (v MutableVec) Scale(factor float64) { // BAD: value receiver, changes lost
	v.X *= factor
	v.Y *= factor
}

// CRT-D0003: Impossible loop condition
func SumRange() int {
	total := 0
	for i := 0; i > 10; i++ { // BAD: never executes
		total += i
	}
	return total
}
