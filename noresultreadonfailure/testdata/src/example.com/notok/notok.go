package notok

import (
	"os"

	"example.com/lib"
)

func mapLookup(m map[string]lib.Thing) {
	if v, ok := m["a"]; !ok {
		lib.Use(v) // want `v is read where the map lookup m\["a"\] may have failed: read it only after ok is known to be true \(if !ok \{ return … \}\), and beside a false ok return your own zero value, not v`
	}
}

func typeAssertion(x any) {
	v, ok := x.(lib.Thing)
	if !ok {
		lib.Use(v) // want `v is read where the type assertion x.\(lib.Thing\) may have failed`
	}
}

func channelReceive(ch chan lib.Thing) {
	v, ok := <-ch
	if !ok {
		lib.Use(v) // want `v is read where the receive <-ch may have failed`
	}
}

func function() {
	v, found := lib.Lookup()
	if !found {
		lib.Use(v) // want `v is read where the call to lib.Lookup may have failed: read it only after found is known to be true`
	}
}

func elseOfOk() {
	v, ok := lib.Lookup()
	if ok {
		return
	}
	lib.UseInt(v.Field) // want `v is read where the call to lib.Lookup may have failed`
}

func standardLibrary() string {
	value, found := os.LookupEnv("HOME")
	if !found {
		return value // want `value is read where the call to os.LookupEnv may have failed`
	}
	return value
}
