// Package lib declares the calls the fixtures make. It isn't analyzed.
package lib

import "errors"

// Thing is a result the fixtures read.
type Thing struct{ Field int }

// Method is called on a result.
func (Thing) Method() {}

// PointerMethod is called on a result held in a variable.
func (*Thing) PointerMethod() {}

// Find returns a Thing, or an error.
func Find() (Thing, error) { return Thing{}, errors.New("not found") }

// Lookup returns a Thing, or false.
func Lookup() (Thing, bool) { return Thing{}, false }

// Use reads a Thing.
func Use(Thing) {}

// UseInt reads an int.
func UseInt(int) {}

// Log reads an error.
func Log(error) {}

// Store finds Things.
type Store struct{}

// Get returns a Thing, or an error.
func (Store) Get() (Thing, error) { return Thing{}, errors.New("not found") }

// Pair returns two Things, or an error.
func Pair() (Thing, Thing, error) { return Thing{}, Thing{}, errors.New("not found") }
