package errnil

import "example.com/lib"

func inside() {
	v, err := lib.Find()
	if err == nil {
		lib.Use(v)
	}
}

func insideWithAField() {
	if v, err := lib.Find(); err == nil {
		lib.UseInt(v.Field)
	}
}

func nilFirst() {
	v, err := lib.Find()
	if nil == err {
		lib.Use(v)
	}
}

func inTheElse() {
	if v, err := lib.Find(); err != nil {
		lib.Log(err)
	} else {
		lib.Use(v)
	}
}
