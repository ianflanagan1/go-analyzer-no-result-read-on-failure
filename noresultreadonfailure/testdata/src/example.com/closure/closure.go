package closure

import "example.com/lib"

func calledOnTheFailurePath() {
	v, err := lib.Find()
	show := func() { lib.Use(v) }
	if err != nil {
		show() // want `v is read where the call to lib.Find may have failed`
		return
	}
	show()
}

func definedBeforeTheCall() {
	var v lib.Thing
	var err error
	show := func() { lib.Use(v) }
	v, err = lib.Find()
	if err != nil {
		show() // want `v is read where the call to lib.Find may have failed`
	}
}

func deferredBeforeTheCheck() {
	v, err := lib.Find()
	defer func() { lib.Use(v) }() // want `v is read where the call to lib.Find may have failed`
	if err != nil {
		return
	}
}
