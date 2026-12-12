package intest

import (
	"testing"

	"example.com/lib"
)

func TestSomething(t *testing.T) {
	v, err := lib.Find()
	if err != nil {
		t.Errorf("finding: %v", err)
	}
	lib.Use(v) // want `v is read where the call to lib.Find may have failed`
}
