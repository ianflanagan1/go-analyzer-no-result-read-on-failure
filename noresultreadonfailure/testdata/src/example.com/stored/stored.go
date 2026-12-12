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
