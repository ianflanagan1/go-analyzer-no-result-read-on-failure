package errnilelse

import "example.com/lib"

func elseBranch() {
	v, err := lib.Find()
	if err == nil {
		lib.Use(v)
	} else {
		lib.Use(v) // want `v is read where the call to lib.Find may have failed`
	}
}
