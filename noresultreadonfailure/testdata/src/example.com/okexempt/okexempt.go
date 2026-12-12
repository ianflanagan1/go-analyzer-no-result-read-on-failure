package okexempt

import (
	"bytes"
	"runtime"
	"slices"
	"strings"
	"sync"
)

func cut(s string) string {
	before, after, found := strings.Cut(s, "=")
	if !found {
		return before
	}
	return after
}

func prefixes(s string, b []byte) (string, []byte) {
	rest, found := strings.CutPrefix(s, "x")
	if !found {
		return rest, b
	}
	restBytes, found := bytes.CutSuffix(b, []byte("y"))
	if !found {
		return rest, restBytes
	}
	return rest, nil
}

func loadOrStore(m *sync.Map) any {
	actual, loaded := m.LoadOrStore("k", 1)
	if !loaded {
		return actual
	}
	return nil
}

func position(xs []int) int {
	i, found := slices.BinarySearch(xs, 3)
	if !found {
		return i
	}
	return -1
}

func frames(fs *runtime.Frames) string {
	frame, more := fs.Next()
	if !more {
		return frame.Function
	}
	return ""
}
