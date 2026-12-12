package generic

func first[T any](get func() (T, error), use func(T)) {
	v, err := get()
	if err != nil {
		use(v) // want `v is read where the call to get may have failed`
	}
}

func lookup[K comparable, V any](m map[K]V, k K, use func(V)) {
	v, ok := m[k]
	if !ok {
		use(v) // want `v is read where the map lookup m\[k\] may have failed`
	}
}
