package checked

import "example.com/lib"

func returned() (lib.Thing, error) {
	v, err := lib.Find()
	if err != nil {
		return lib.Thing{}, err
	}
	lib.Use(v)
	return v, nil
}

func withAField() (int, error) {
	v, err := lib.Find()
	if err != nil {
		return 0, err
	}
	v.PointerMethod()
	return v.Field, nil
}

func panicked() {
	v, err := lib.Find()
	if err != nil {
		panic(err)
	}
	lib.Use(v)
}

func checkedTwice() {
	v, err := lib.Find()
	if err != nil {
		lib.Log(err)
	}
	if err != nil {
		return
	}
	lib.Use(v)
}

func namedErrorResultReadByADeferredClosure() (err error) {
	defer func() {
		if err != nil {
			lib.Log(err)
		}
	}()
	var v lib.Thing
	v, err = lib.Find()
	if err != nil {
		return err
	}
	lib.Use(v)
	return nil
}
