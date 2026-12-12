package loops

import "example.com/lib"

func continued(n int) {
	for range n {
		v, err := lib.Find()
		if err != nil {
			continue
		}
		lib.Use(v)
	}
}

func broken(n int) {
	for range n {
		v, err := lib.Find()
		if err != nil {
			break
		}
		lib.UseInt(v.Field)
	}
}

func lastFound(n int) lib.Thing {
	var last lib.Thing
	for range n {
		v, err := lib.Find()
		if err != nil {
			continue
		}
		last = v
	}
	return last
}

func readAtTheTopOfTheLoop(n int) {
	var v lib.Thing
	var err error
	for range n {
		lib.UseInt(v.Field)
		v, err = lib.Find()
		if err != nil {
			return
		}
	}
}
