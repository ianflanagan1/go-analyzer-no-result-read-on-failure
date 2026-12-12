package fatal

import (
	"testing"

	"example.com/lib"
)

func TestFatal(t *testing.T) {
	v, err := lib.Find()
	if err != nil {
		t.Fatalf("finding: %v", err)
	}
	lib.Use(v)
}

func check(tb testing.TB) {
	v, err := lib.Find()
	if err != nil {
		tb.Fatal(err)
	}
	lib.Use(v)
}

func TestSkip(t *testing.T) {
	check(t)
	v, err := lib.Find()
	if err != nil {
		t.Skip("no thing")
	}
	lib.Use(v)
}
