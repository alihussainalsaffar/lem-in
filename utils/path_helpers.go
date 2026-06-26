package utils

/*
returns the number of steps in each path.
*/
func getLens(paths [][]*Room) []int {
	lens := make([]int, len(paths))
	for i, path := range paths {
		lens[i] = len(path) - 1
	}
	return lens
}

/*
how many ants can start on each path
For a path of length l, starts = max(0, turns - l + 1).
*/
func countStarts(lens []int, turns int) []int {
	starts := make([]int, len(lens))
	for i, l := range lens {
		c := turns - l + 1
		if c < 0 {
			c = 0
		}
		starts[i] = c
	}
	return starts
}

/*
reduces the start counts to the amount of 'ants'.
*/
func trimStarts(starts []int, ants int) []int {
	total := 0
	for _, s := range starts {
		total += s
	}
	for i := len(starts) - 1; total > ants && i >= 0; i-- {
		if starts[i] > 0 {
			take := starts[i]
			if take > total-ants {
				take = total - ants
			}
			starts[i] -= take
			total -= take
		}
	}
	return starts
}

/*
gives each ant which path to take
*/
func planOrder(starts []int) []int {
	var order []int
	active := true
	n := len(starts)

	for active {
		active = false
		for i := 0; i < n; i++ {
			if starts[i] > 0 {
				order = append(order, i)
				starts[i]--
				active = true
			}
		}
	}
	return order
}
