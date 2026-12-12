package stored

import "example.com/lib"

type holder struct{ thing lib.Thing }

var global lib.Thing

func intoAField(h *holder) error {
	var err error
	h.thing, err = lib.Find() // want `h.thing is read where the call to lib.Find may have failed`
	if err != nil {
		return err
	}
	return nil
}

func intoAGlobal() error {
	var err error
	global, err = lib.Find() // want `global is read where the call to lib.Find may have failed`
	return err
}

var pointer *lib.Thing

func addressIntoAGlobal() error {
	v, err := lib.Find()
	pointer = &v // want `v is read where the call to lib.Find may have failed`
	return err
}

type outcome struct{ err error }

func errorIntoAField(o *outcome) {
	var v lib.Thing
	v, o.err = lib.Find()
	lib.Use(v) // want `v is read where the call to lib.Find may have failed`
}
