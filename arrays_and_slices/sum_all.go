package main

func SumAll(slices ...[]int) []int {
	sums := []int{}
	for _, slice := range slices {
		sums = append(sums, Sum(slice))
	}
	return sums
}

func SumAllTails(slices ...[]int) []int {
	sums := []int{}
	for _, slice := range slices {
		if len(slice) > 1 {
			sums = append(sums, Sum(slice[1:]))
		} else {
			sums = append(sums, 0)
		}
	}
	return sums
}
