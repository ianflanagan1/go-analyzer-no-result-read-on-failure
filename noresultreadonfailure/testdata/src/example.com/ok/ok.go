package ok

import "example.com/lib"

func mapLookup(m map[string]lib.Thing) {
	if v, ok := m["a"]; ok {
		lib.Use(v)
	}
}

func typeAssertion(x any) {
	v, ok := x.(lib.Thing)
	if !ok {
		return
	}
	lib.Use(v)
}

func channelReceive(ch chan lib.Thing) {
	v, ok := <-ch
	if !ok {
		return
	}
	lib.UseInt(v.Field)
}

func function() {
	v, found := lib.Lookup()
	if !found {
		return
	}
	lib.Use(v)
}

func comparedWithTrue() {
	v, ok := lib.Lookup()
	if ok == true {
		lib.Use(v)
	}
}
