package tailcall

import (
	"errors"

	"example.com/lib"
)

func forwarded() (lib.Thing, error) {
	return lib.Find() // want `returning the call to lib.Find whole passes on its results where it may have failed: assign them, check the error \(if err != nil \{ return …, err \}\), and beside the error return your own zero value`
}

func forwardedOk() (lib.Thing, bool) {
	return lib.Lookup() // want `returning the call to lib.Lookup whole passes on its results where it may have failed: assign them, check ok`
}

func check() error { return errors.New("failed") }

func onlyAnError() error {
	return check()
}
