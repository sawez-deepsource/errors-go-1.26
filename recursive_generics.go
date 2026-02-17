package go126demo

import "fmt"

// ============================================================
// Go 1.26 Feature: Self-Referential Generic Type Constraints
// ============================================================

// GOOD: F-bounded polymorphism — type constrains itself
type Adder[A Adder[A]] interface {
	Add(A) A
}

// GOOD: Ordered constraint referencing itself
type Ordered[T Ordered[T]] interface {
	Less(T) bool
}

// GOOD: Builder pattern with self-referential constraint
type Builder[B Builder[B]] interface {
	WithName(string) B
	Build() string
}

// Concrete types implementing self-referential interfaces

type Vec2D struct {
	X, Y float64
}

func (v Vec2D) Add(other Vec2D) Vec2D {
	return Vec2D{X: v.X + other.X, Y: v.Y + other.Y}
}

func (v Vec2D) Less(other Vec2D) bool {
	return v.X*v.X+v.Y*v.Y < other.X*other.X+other.Y*other.Y
}

type Vec3D struct {
	X, Y, Z float64
}

func (v Vec3D) Add(other Vec3D) Vec3D {
	return Vec3D{X: v.X + other.X, Y: v.Y + other.Y, Z: v.Z + other.Z}
}

type SortedInt int

func (s SortedInt) Less(other SortedInt) bool {
	return s < other
}

// GOOD: Generic function with self-referential constraint
func Sum[A Adder[A]](items ...A) A {
	var result A
	for _, item := range items {
		result = result.Add(item)
	}
	return result
}

// GOOD: Generic sort with self-referential Ordered constraint
func IsSorted[T Ordered[T]](items []T) bool {
	for i := 1; i < len(items); i++ {
		if items[i].Less(items[i-1]) {
			return false
		}
	}
	return true
}

// GOOD: Generic min using Ordered
func Min[T Ordered[T]](a, b T) T {
	if a.Less(b) {
		return a
	}
	return b
}

// HTMLBuilder implementing Builder constraint
type HTMLBuilder struct {
	name string
}

func (h HTMLBuilder) WithName(name string) HTMLBuilder {
	h.name = name
	return h
}

func (h HTMLBuilder) Build() string {
	return fmt.Sprintf("<div>%s</div>", h.name)
}

func DemoGenerics() string {
	v1 := Vec2D{1, 2}
	v2 := Vec2D{3, 4}
	v3 := Vec2D{5, 6}
	result := Sum(v1, v2, v3)
	return fmt.Sprintf("Sum: (%f, %f)", result.X, result.Y)
}

// -------------------------------------------------------
// ISSUES: Bugs planted in self-referential generics context
// -------------------------------------------------------

// VET / SCC-SA4020: Unreachable code after return
func BadGenericUsage() string {
	v := Vec2D{1, 2}
	result := v.Add(Vec2D{3, 4})
	return fmt.Sprintf("(%f, %f)", result.X, result.Y)
	fmt.Println("unreachable") // BAD: unreachable code
	return ""                  // BAD: unreachable code
}

// RVV-B0006: Value receiver modifies field (modification lost)
type MutableVec struct {
	X, Y float64
}

func (v MutableVec) Scale(factor float64) { // BAD: value receiver, changes lost
	v.X *= factor
	v.Y *= factor
}

// GO-W5006: Comparing address of variable against nil (always false)
func CheckVecNonNil() bool {
	v := Vec2D{1, 2}
	return &v != nil // BAD: address of local variable is never nil
}

// CRT-D0003: Impossible loop condition (never executes)
func SumRange() int {
	total := 0
	for i := 0; i > 10; i++ { // BAD: condition is immediately false
		total += i
	}
	return total
}

// CRT-D0004: Unreachable case in switch
func ClassifyVec(v Vec2D) string {
	mag := v.X*v.X + v.Y*v.Y
	switch {
	case mag == 0:
		return "zero"
	case mag > 0:
		return "positive"
	case mag >= 1: // BAD: unreachable, all >= 1 are already > 0
		return "unit or larger"
	default:
		return "unknown"
	}
}

// VET-V0004: Redundant boolean condition
func IsSpecialVec(v Vec2D) bool {
	return v.X > 0 && v.Y > 0 || v.X > 0 && v.Y > 0 // BAD: duplicate expression
}

// GO-W5009: Negative zero constant (Go constants can't express -0.0)
func NegativeZeroVec() Vec2D {
	return Vec2D{X: -0.0, Y: -0.0} // BAD: -0.0 is just 0.0 as a constant
}

// CRT-P0001: Multiple appends can be combined
func CollectVecs() []Vec2D {
	var vecs []Vec2D
	vecs = append(vecs, Vec2D{1, 0}) // BAD: can combine
	vecs = append(vecs, Vec2D{0, 1}) // BAD: into single append
	vecs = append(vecs, Vec2D{1, 1})
	return vecs
}
