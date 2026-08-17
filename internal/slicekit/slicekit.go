package slicekit

func Filter(src []int, keep func(int) bool) []int {
	// Allocate an independent backing array so the returned slice never
	// aliases src. Appending to the result must not mutate elements that
	// were filtered out (or any element of src).
	dst := make([]int, 0, len(src))
	for _, v := range src {
		if keep(v) {
			dst = append(dst, v)
		}
	}
	return dst
}
