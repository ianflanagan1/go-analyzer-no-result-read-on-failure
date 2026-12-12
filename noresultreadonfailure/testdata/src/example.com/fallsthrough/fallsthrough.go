package fallsthrough

import "example.com/lib"

func logged() {
	v, err := lib.Find()
	if err != nil {
		lib.Log(err)
	}
	lib.Use(v) // want `v is read where the call to lib.Find may have failed`
}

func loggedWithField() {
	v, err := lib.Find()
	if err != nil {
		lib.Log(err)
	}
	lib.UseInt(v.Field) // want `v is read where the call to lib.Find may have failed`
}
