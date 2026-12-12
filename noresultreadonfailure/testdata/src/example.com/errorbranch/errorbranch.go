package errorbranch

import "example.com/lib"

func passed() {
	v, err := lib.Find()
	if err != nil {
		lib.Use(v) // want `v is read where the call to lib.Find may have failed: read it only after err is known to be nil \(if err != nil \{ return … \}\), and beside the error return your own zero value, not v`
	}
}

func field() {
	v, err := lib.Find()
	if err != nil {
		lib.UseInt(v.Field) // want `v is read where the call to lib.Find may have failed`
	}
}

func method() {
	v, err := lib.Find()
	if err != nil {
		v.Method() // want `v is read where the call to lib.Find may have failed`
	}
}

func pointerMethod() {
	v, err := lib.Find()
	if err != nil {
		v.PointerMethod() // want `v is read where the call to lib.Find may have failed`
		return
	}
	v.PointerMethod()
}

func methodCall(s lib.Store) {
	thing, err := s.Get()
	if err != nil {
		lib.Use(thing) // want `thing is read where the call to s.Get may have failed`
	}
}
