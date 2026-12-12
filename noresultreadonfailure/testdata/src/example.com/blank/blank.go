package blank

import "example.com/lib"

func resultDiscarded() {
	_, err := lib.Find()
	if err != nil {
		lib.Log(err)
	}
}

func errorDropped() {
	v, _ := lib.Find()
	lib.Use(v)
}

func neverUsed() {
	v, err := lib.Find()
	_ = v
	if err != nil {
		return
	}
}
