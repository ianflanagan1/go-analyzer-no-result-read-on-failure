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

func fallsThroughToAJoin(find bool) {
	var v lib.Thing
	if find {
		var err error
		v, err = lib.Find()
		if err != nil {
			lib.Log(err)
		}
	}
	lib.Use(v) // want `v is read where the call to lib.Find may have failed`
}

func fallsThroughInALoop(finds []bool) {
	var v lib.Thing
	for _, find := range finds {
		if find {
			var err error
			v, err = lib.Find()
			if err != nil {
				lib.Log(err)
			}
		}
		lib.Use(v) // want `v is read where the call to lib.Find may have failed`
	}
}
