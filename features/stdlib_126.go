package features

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
)

// ============================================================
// Go 1.26 Feature: errors.AsType[T] — generic error unwrapping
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

// Go 1.26: type-safe error unwrapping
func HandleErrorNew(err error) string {
	if nf, ok := errors.AsType[*NotFoundError](err); ok {
		return fmt.Sprintf("Not found: %s", nf.Resource)
	}
	if pe, ok := errors.AsType[*PermissionError](err); ok {
		return fmt.Sprintf("Permission denied: %s", pe.User)
	}
	return "unknown error"
}

// ============================================================
// Go 1.26 Feature: bytes.Buffer.Peek
// ============================================================

func PeekBuffer(data []byte) ([]byte, error) {
	buf := bytes.NewBuffer(data)
	peeked, err := buf.Peek(4)
	if err != nil {
		return nil, err
	}
	return peeked, nil
}

// ============================================================
// Go 1.26 Feature: reflect iterator methods
// ============================================================

// Range over struct fields (Go 1.26 reflect.Type.Fields)
func StructFieldNames(v any) []string {
	var names []string
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	for f := range typ.Fields() {
		names = append(names, f.Name)
	}
	return names
}

// Range over methods
func MethodNames(v any) []string {
	var names []string
	typ := reflect.TypeOf(v)
	for m := range typ.Methods() {
		names = append(names, m.Name)
	}
	return names
}
