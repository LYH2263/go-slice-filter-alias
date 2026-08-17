package slicekit

func Filter(src []int, keep func(int) bool) []int {
	dst := src[:0] // BUG: reuse backing array
	for _, v := range src {
		if keep(v) {
			dst = append(dst, v)
		}
	}
	return dst
}
