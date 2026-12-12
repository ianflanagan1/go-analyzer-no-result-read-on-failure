package beforecheck

import "example.com/lib"

func before() {
	v, err := lib.Find()
	lib.Use(v) // want `v is read where the call to lib.Find may have failed`
	if err != nil {
		return
	}
}

func beforeWithField() error {
	v, err := lib.Find()
	lib.UseInt(v.Field) // want `v is read where the call to lib.Find may have failed`
	return err
}

func beforeWithVar() {
	var v, err = lib.Find()
	lib.Use(v) // want `v is read where the call to lib.Find may have failed`
	if err != nil {
		return
	}
}
