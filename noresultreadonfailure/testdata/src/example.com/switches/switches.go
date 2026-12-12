package switches

import (
	"errors"

	"example.com/lib"
)

var errMissing = errors.New("missing")

func tagless() error {
	v, err := lib.Find()
	switch {
	case errors.Is(err, errMissing):
		return nil
	case err != nil:
		return err
	}
	lib.Use(v)
	return nil
}

func onTheError() {
	v, err := lib.Find()
	switch err {
	case nil:
		lib.Use(v)
	default:
		lib.Log(err)
	}
}

// typeSwitchArray reads the variable a type switch binds in its case. The
// case copies the array into a local variable, which happens only where the
// assertion succeeded.
func typeSwitchArray(v any) any {
	switch u := v.(type) {
	case [2]any:
		return u[0]
	}
	return nil
}

// typeSwitchArrayInCall passes an element of that variable to a comma-ok
// call, whose own result is checked.
func typeSwitchArrayInCall(v any) (int, bool) {
	switch u := v.(type) {
	case [2]any:
		if n, ok := asInt(u[0]); ok {
			return n, true
		}
	}
	return 0, false
}

func asInt(v any) (int, bool) {
	n, ok := v.(int)
	if !ok {
		return 0, false
	}
	return n, true
}
