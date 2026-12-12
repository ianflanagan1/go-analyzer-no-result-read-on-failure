package forwarded

import "example.com/lib"

func insideTheFailureBranch() (lib.Thing, error) {
	v, err := lib.Find()
	if err != nil {
		return v, err // want `v is read where the call to lib.Find may have failed`
	}
	return v, nil
}

func unchecked() (lib.Thing, error) {
	v, err := lib.Find()
	return v, err // want `v is read where the call to lib.Find may have failed`
}

func withAField() (int, error) {
	v, err := lib.Find()
	if err != nil {
		return v.Field, err // want `v is read where the call to lib.Find may have failed`
	}
	return v.Field, nil
}
