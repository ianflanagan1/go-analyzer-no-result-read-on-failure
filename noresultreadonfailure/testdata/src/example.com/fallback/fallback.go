package fallback

import "example.com/lib"

func replaced() {
	v, err := lib.Find()
	if err != nil {
		v = lib.Thing{Field: 1}
	}
	lib.Use(v)
}

func replacedWithAField() {
	v, err := lib.Find()
	if err != nil {
		v = lib.Thing{Field: 1}
	}
	lib.UseInt(v.Field)
}
