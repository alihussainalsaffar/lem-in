package utils

/*
runs the simulation.
*/
func SimulateMulti(g *Graph, paths [][]*Room) []string {
	if len(paths) == 0 {
		return nil
	}

	/* pick a path for every ant, with minimal turns */
	plan := assignPaths(paths, g.Ants)

	/* queues of ants waiting to start on each path */
	wait := make([][]int, len(paths))
	for ant, p := range plan {
		wait[p] = append(wait[p], ant)
	}

	/* per-ant state */
	loc := make([]int, len(plan)) /* index in its path, 0 = still at Start */
	going := make([]bool, len(plan))

	busy := map[*Room]int{}

	done := 0

	var out []string

	for done < len(plan) {

		moves := moveAnts(g, paths, loc, going, busy, &done, plan)

		moves = append(moves, startAnts(g, paths, wait, going, loc, busy, &done)...)

		/* record moves */
		if len(moves) > 0 {
			out = append(out, formatMoves(moves))
		}
	}
	return out
}
