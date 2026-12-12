package closurechecked

import "example.com/lib"

func calledOnlyOnSuccess() {
	v, err := lib.Find()
	show := func() { lib.Use(v) }
	if err != nil {
		return
	}
	show()
}

func deferredAfterTheCheck() {
	v, err := lib.Find()
	if err != nil {
		return
	}
	defer func() { lib.Use(v) }()
}

func closureOnlyWrites() {
	var v lib.Thing
	reset := func() { v = lib.Thing{} }
	v, err := lib.Find()
	if err != nil {
		reset()
		return
	}
	lib.Use(v)
}
