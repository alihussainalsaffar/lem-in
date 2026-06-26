package utils

import (
	"sort"
)

/*
finds simple paths (no room repeats) from Start to End.
It uses DFS and stops once it collects all paths.
*/
func allPaths(g *Graph) [][]*Room {
	var res [][]*Room
	path := []*Room{}
	visited := map[*Room]bool{}

	var dfs func(*Room)
	dfs = func(r *Room) {
		/* reached End: save a copy of the path + this room */
		if r == g.End {
			p := append(append([]*Room{}, path...), r)
			res = append(res, p)
			return
		}

		/* go deeper */
		visited[r] = true
		path = append(path, r)

		/* try all neighbors we haven't visited in this path */
		for _, nb := range r.Links {
			if !visited[nb] {
				dfs(nb)
			}
		}
		/* backtrack */
		path = path[:len(path)-1]
		visited[r] = false
	}

	dfs(g.Start)
	return res
}

/*
finds the best non-overlaping paths
*/
func bestDisjointPaths(all [][]*Room, ants int) [][]*Room {
	/* start with a very large "worst" number of turns (9223372036854775807)*/
	bestTurns := int(^uint(0) >> 1)
	var best [][]*Room
	var bestIdx []int
	var rec func(int, [][]*Room, []int, map[*Room]bool)

	rec = func(i int, cur [][]*Room, idxs []int, used map[*Room]bool) {
		/* did you arrive to the end */
		if i == len(all) {
			if len(cur) == 0 {
				return
			}

			/* steps of each chosen path */
			lens := make([]int, len(cur))
			for j, p := range cur {
				lens[j] = len(p) - 1
			}

			t := countTurns(ants, lens)

			better := false
			if t < bestTurns {
				better = true
			} else if t == bestTurns {
				/* tie: prefer smaller index */
				for k := 0; k < len(idxs) && k < len(bestIdx); k++ {
					if idxs[k] < bestIdx[k] {
						better = true
						break
					} else if idxs[k] > bestIdx[k] {
						break
					}
				}
				/* still tied: prefer fewer paths */
				if !better && len(idxs) < len(bestIdx) {
					better = true
				}
			}

			if better {
				bestTurns = t
				best = append([][]*Room{}, cur...)
				bestIdx = append([]int{}, idxs...)
			}
			return
		}

		rec(i+1, cur, idxs, used)

		/* try to use this path if all rooms are free */
		p := all[i]
		valid := true
		for _, r := range p[1 : len(p)-1] {
			if used[r] {
				valid = false
				break
			}
		}
		if valid {
			/* mark middle rooms as used and go deeper */
			for _, r := range p[1 : len(p)-1] {
				used[r] = true
			}
			rec(i+1, append(cur, p), append(idxs, i), used)
			/* unmark for backtracking */
			for _, r := range p[1 : len(p)-1] {
				delete(used, r)
			}
		}
	}

	rec(0, nil, nil, map[*Room]bool{})
	return best
}

/*
picks best non-overlapping simple paths set for our ants
*/
func FindPaths(g *Graph) [][]*Room {
	all := allPaths(g)

	/* sort by path length */
	sort.SliceStable(all, func(i, j int) bool {
		li, lj := len(all[i]), len(all[j])
		if li == lj {
			return i < j
		}
		return li < lj
	})

	return bestDisjointPaths(all, g.Ants)
}

func countTurns(ants int, lens []int) int {
	for turns := 1; ; turns++ {
		total := 0
		for _, l := range lens {
			if turns-l >= 0 {
				total += turns - l + 1
			}
		}
		if total >= ants {
			return turns
		}
	}
}

/*
returns for each ant which path index it should take.
*/
func assignPaths(paths [][]*Room, ants int) []int {
	lens := getLens(paths)
	turns := countTurns(ants, lens)
	starts := countStarts(lens, turns)
	starts = trimStarts(starts, ants)
	/* order by path index */
	return planOrder(starts)
}
