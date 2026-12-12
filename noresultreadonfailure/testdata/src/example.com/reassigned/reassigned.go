package reassigned

import "example.com/lib"

func retried() {
	v, err := lib.Find()
	if err != nil {
		v, err = lib.Find()
		if err != nil {
			return
		}
	}
	lib.Use(v)
}

func replacedAfterAFailureThatFallsThrough() {
	v, err := lib.Find()
	if err != nil {
		lib.Log(err)
	}
	v, err = lib.Find()
	if err != nil {
		return
	}
	lib.UseInt(v.Field)
}
