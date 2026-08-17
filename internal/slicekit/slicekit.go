package slicekit

func Filter(src []int, keep func(int) bool) []int {
	out := make([]int, 0, len(src))
	for _, v := range src {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}
