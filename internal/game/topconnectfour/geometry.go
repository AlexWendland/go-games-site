package topconnectfour

// GeometryFunc normalises an (row, col) coordinate to a board position within
// [0, boardSize). Returns (-1, -1) when the position is off the board for
// topologies that have boundaries (e.g. NO_GEOMETRY, BAND, MOBIUS).
type GeometryFunc func(boardSize, row, col int) (int, int)

// mod returns the mathematical (non-negative) modulus of a and b.
// Go's % operator can return negative values when a is negative.
func mod(a, b int) int {
	return ((a % b) + b) % b
}

// floorDiv returns the floor division of a by b, matching Python's // operator.
// Go's / operator truncates toward zero, while Python's // floors toward -inf.
func floorDiv(a, b int) int {
	q := a / b
	if (a^b) < 0 && q*b != a {
		q--
	}
	return q
}

// noGeometry is the classic flat board – positions outside [0,boardSize) are invalid.
func noGeometry(boardSize, row, col int) (int, int) {
	if row < 0 || row >= boardSize || col < 0 || col >= boardSize {
		return -1, -1
	}
	return row, col
}

// torusGeometry wraps both rows and columns (play on a doughnut).
func torusGeometry(boardSize, row, col int) (int, int) {
	return mod(row, boardSize), mod(col, boardSize)
}

// bandGeometry wraps columns only; rows must stay in bounds.
func bandGeometry(boardSize, row, col int) (int, int) {
	if row < 0 || row >= boardSize {
		return -1, -1
	}
	return row, mod(col, boardSize)
}

// mobiusGeometry wraps columns with a row-flip on each half-twist.
func mobiusGeometry(boardSize, row, col int) (int, int) {
	if row < 0 || row >= boardSize {
		return -1, -1
	}
	flipCount := floorDiv(col, boardSize)
	col = mod(col, boardSize)
	if mod(flipCount, 2) == 1 {
		row = boardSize - 1 - row
	}
	return row, col
}

// kleinGeometry is a Klein bottle: columns wrap with row-flip, rows wrap normally.
func kleinGeometry(boardSize, row, col int) (int, int) {
	row = mod(row, boardSize)
	flipCount := floorDiv(col, boardSize)
	col = mod(col, boardSize)
	if mod(flipCount, 2) == 1 {
		row = boardSize - 1 - row
	}
	return row, col
}

// rp2Geometry is the real projective plane: both edges identified with a flip.
// When columns overflow, rows get flipped; when rows overflow, columns get flipped.
func rp2Geometry(boardSize, row, col int) (int, int) {
	colFlipCount := floorDiv(col, boardSize)
	rowFlipCount := floorDiv(row, boardSize)
	row = mod(row, boardSize)
	col = mod(col, boardSize)
	if mod(colFlipCount, 2) == 1 {
		row = boardSize - 1 - row
	}
	if mod(rowFlipCount, 2) == 1 {
		col = boardSize - 1 - col
	}
	return row, col
}

// sphereGeometry maps the board onto a sphere by identifying edges in a
// rotation-based way (adjacent edges are identified).
func sphereGeometry(boardSize, row, col int) (int, int) {
	for i := 0; i < 8; i++ {
		if row >= 0 && row < boardSize && col >= 0 && col < boardSize {
			return row, col
		}
		if row >= boardSize {
			row, col = col, 2*boardSize-row-1
		} else if row < 0 {
			row, col = col, (-row)-1
		} else if col >= boardSize {
			col, row = row, 2*boardSize-col-1
		} else { // col < 0
			col, row = row, (-col)-1
		}
	}
	return row, col
}

var geometryFuncs = map[string]GeometryFunc{
	"no_geometry": noGeometry,
	"torus":       torusGeometry,
	"band":        bandGeometry,
	"mobius":      mobiusGeometry,
	"klein":       kleinGeometry,
	"rp2":         rp2Geometry,
	"sphere":      sphereGeometry,
}
