package shortcircuit

import "example.com/lib"

func orElse() error {
	v, err := lib.Find()
	if err != nil || v.Field == 0 {
		return err
	}
	lib.Use(v)
	return nil
}

func andAlso() {
	v, ok := lib.Lookup()
	if ok && v.Field > 0 {
		lib.Use(v)
	}
}
