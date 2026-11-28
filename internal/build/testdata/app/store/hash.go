package store

// Hash is written in Go; Gim code in the package and outside it can call it.
func Hash(s string) int {
	h := 0
	for _, r := range s {
		h = h*31 + int(r)
	}
	return h % 1000
}
