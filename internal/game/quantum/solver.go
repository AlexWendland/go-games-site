package quantum

// solutionResult holds the outcome of the constraint solver.
type solutionResult struct {
	hasSolution         bool
	minimumRequirements map[int]map[int]int // player -> suit -> min count
}

// getHandSolution checks feasibility and computes per-cell minimums.
//
// Feasibility uses backtracking over the n×n integer transportation matrix.
// For each (player, suit) cell, the minimum across all feasible solutions
// is found by trying the lowest possible value and checking feasibility.
func getHandSolution(hands map[int]*QuantumHand) solutionResult {
	n := len(hands)
	if n == 0 {
		return solutionResult{}
	}

	lb := make([][]int, n)
	ub := make([][]int, n)
	rowSums := make([]int, n)
	for p := 0; p < n; p++ {
		lb[p] = make([]int, n)
		ub[p] = make([]int, n)
		rowSums[p] = hands[p].totalCards()
		for s := 0; s < n; s++ {
			lb[p][s], ub[p][s] = hands[p].bounds(s)
		}
	}
	colSums := make([]int, n)
	for s := 0; s < n; s++ {
		colSums[s] = cardsPerSuit
	}

	if !feasible(n, lb, ub, rowSums, colSums) {
		return solutionResult{}
	}

	minReqs := make(map[int]map[int]int)
	for p := 0; p < n; p++ {
		minReqs[p] = make(map[int]int)
		for s := 0; s < n; s++ {
			minReqs[p][s] = findCellMin(n, lb, ub, rowSums, colSums, p, s)
		}
	}

	return solutionResult{hasSolution: true, minimumRequirements: minReqs}
}

// feasible checks if the transportation problem has at least one integer solution.
func feasible(n int, lb, ub [][]int, rowSums, colSums []int) bool {
	matrix := make([][]int, n)
	for p := 0; p < n; p++ {
		matrix[p] = make([]int, n)
	}
	rowRem := append([]int(nil), rowSums...)
	colRem := append([]int(nil), colSums...)
	return backtrack(matrix, 0, 0, n, lb, ub, rowRem, colRem)
}

// findCellMin finds the minimum value of cell (targetP, targetS) across all feasible solutions.
func findCellMin(n int, lb, ub [][]int, rowSums, colSums []int, targetP, targetS int) int {
	origLB := lb[targetP][targetS]
	origUB := ub[targetP][targetS]
	for k := origLB; k <= origUB; k++ {
		lb[targetP][targetS] = k
		ub[targetP][targetS] = k
		if feasible(n, lb, ub, rowSums, colSums) {
			lb[targetP][targetS] = origLB
			ub[targetP][targetS] = origUB
			return k
		}
	}
	lb[targetP][targetS] = origLB
	ub[targetP][targetS] = origUB
	return origLB
}

// backtrack fills the matrix row-by-row, suit-by-suit.
// rowRem[p] = remaining cards to assign in suits s..n-1 for player p.
// colRem[s] = remaining cards to assign in suits s for players p..n-1.
func backtrack(matrix [][]int, p, s, n int, lb, ub [][]int, rowRem, colRem []int) bool {
	if p == n {
		for _, c := range colRem {
			if c != 0 {
				return false
			}
		}
		return true
	}

	nextP, nextS := p, s+1
	if nextS == n {
		nextP, nextS = p+1, 0
	}

	// Tighten bounds by row constraint.
	sumLBNext, sumUBNext := 0, 0
	for t := s + 1; t < n; t++ {
		sumLBNext += lb[p][t]
		sumUBNext += ub[p][t]
	}
	lo := max(lb[p][s], rowRem[p]-sumUBNext)
	hi := min(ub[p][s], rowRem[p]-sumLBNext)

	// Tighten bounds by column constraint.
	sumLBBelow, sumUBBelow := 0, 0
	for q := p + 1; q < n; q++ {
		sumLBBelow += lb[q][s]
		sumUBBelow += ub[q][s]
	}
	lo = max(lo, colRem[s]-sumUBBelow)
	hi = min(hi, colRem[s]-sumLBBelow)

	if lo > hi {
		return false
	}

	for v := lo; v <= hi; v++ {
		matrix[p][s] = v
		rowRem[p] -= v
		colRem[s] -= v
		if backtrack(matrix, nextP, nextS, n, lb, ub, rowRem, colRem) {
			return true
		}
		rowRem[p] += v
		colRem[s] += v
	}
	return false
}
