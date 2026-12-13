package order

import "example.com/lib"

func both() {
	first, second, err := lib.Pair()
	if err != nil {
		lib.Use(first)  // want `first is read where the call to lib.Pair may have failed`
		lib.Use(second) // want `second is read where the call to lib.Pair may have failed`
	}
}
