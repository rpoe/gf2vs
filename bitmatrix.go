// Ralf Poeppel, 2026
//
// This file implements matrices of bits of arbitrary size.

package gf2vs

import (
	"fmt"
	"math/bits"
	"slices"
)

// BitMatrix the type of a bit matrix.
// We use a 2-dimensional array of uint8 as we only have values 0 an 1.
type BitMatrix [][]uint8

// String returns string representation of the matrix.
func (bm *BitMatrix) String() (str string) {
	symbols := []string{"0", "1"} // map value tor string, we suppot only values 0 and 1
	for i, bmRow := range *bm {
		if i != 0 {
			str += "\n"
		}
		for j, b := range bmRow {
			if j != 0 {
				str += " "
			}
			str += symbols[b]
		}
	}
	return
}

// RowReducedEcholonForm convert a binary Matrix to row reduced echolon form,
// and return the rank of the matrix, for mr bits on right side.
// Zero lines at the end are trimmed from the matrix.
// If last line has only values on right side we have a contradiction,
// the corresponding linear system of equations has no solution, ok will be false,
// rank is last valid line and matrix is not trimmed.
func (bm *BitMatrix) RowReducedEcholonForm(mr int) (rank int, ok bool) {
	ok = true
	rowCount := len(*bm)
	if rowCount == 0 {
		return 0, true
	}
	columnCount := len((*bm)[0])
	pivotRow := 0
	pivotColumn := 0
	for row := range rowCount {
		// search pivot row
		pivotRow = row
		pivotFound := false
		for j := pivotColumn; j < columnCount; j++ {
			for i := pivotRow; i < rowCount; i++ {
				if (*bm)[i][j] == 1 {
					pivotColumn = j
					pivotRow = i
					pivotFound = true
					break
				}
			}
			if pivotFound {
				break
			}
		}

		// is pivot column on right side
		if pivotColumn >= columnCount-mr {
			// left side is 0, right > 0, contradiction
			return pivotRow, false
		}

		// was a pivot found
		if !pivotFound {
			// no pivot pivotFound, remaining rows are zero rows
			// rank equals pivotRow, we are done
			(*bm) = (*bm)[:pivotRow]
			return pivotRow, true
		}

		// do we need to swap
		if pivotRow != row {
			(*bm)[pivotRow], (*bm)[row] = (*bm)[row], (*bm)[pivotRow]
		}

		// add row to all remaining rows
		for i := row + 1; i < rowCount; i++ {
			// only on rows where the pivot column has value 1
			if (*bm)[i][pivotColumn] == 1 {
				for j := pivotColumn; j < columnCount; j++ {
					(*bm)[i][j] ^= (*bm)[row][j]
				}
			}
		}
		// add row to all previous rows
		for i := 0; i < row; i++ {
			// only on rows where the pivot column has value 1
			if (*bm)[i][pivotColumn] == 1 {
				for j := pivotColumn; j < columnCount; j++ {
					(*bm)[i][j] ^= (*bm)[row][j]
				}
			}
		}
	}

	// all rows processed
	return pivotRow + 1, true
}

// XorSatSolveError holds the error messages of XorSatSolver.
type XorSatSolveError struct {
	What string
}

// Error return the error messages as string.
func (e *XorSatSolveError) Error() string {
	return fmt.Sprint(e.What)
}

// SolutionFromRref determine the solution of an augmented coefficient BitMatrix
// which is in row reduced echolon form with mr right sides, result vector holds
// for each variable a value between -1 and 2**mr-1.
// The value may be 0.
// -1 is returned for rows not in row reduced echolon form and
// error is set to "Incomplete Solution returned".
// Maximum value of mr supported is bits.UintSize - 1
// Other errors are set on invalid input.
func (bm *BitMatrix) SolutionFromRref(mr int) (sol []int, err error) {
	if mr <= 0 {
		return nil, &XorSatSolveError{"No values on right side"}
	}
	if mr > bits.UintSize-1 { // bit len of int
		msg := fmt.Sprintf("#right:mr=%v to big for int on this processor", mr)
		return nil, &XorSatSolveError{msg}
	}

	ln := len(*bm) // TODO rename to lines
	if ln == 0 {
		return nil, &XorSatSolveError{"Given BitMatrix has no elements"}
	}

	// check row length, need to be bigger as count of rows + bits on right side
	columnCount := len((*bm)[0])
	if columnCount < mr+ln {
		msg := fmt.Sprintf("Row length=%v to short, "+
			"#rows:ln=%v, #right:mr=%v", columnCount, ln, mr)
		return nil, &XorSatSolveError{msg}
	}

	// size of square system matrix
	matSize := columnCount - mr

	// preset solution to unknown
	countSol := 0
	sol = make([]int, columnCount-mr)
	for i := range sol {
		sol[i] = -1
	}

	leftZero := make([]uint8, matSize)
	for _, r := range *bm {
		left := r[:matSize]
		right := r[matSize:]
		// test on contradiction
		if slices.Equal(left, leftZero) {
			return nil, &XorSatSolveError{"Contradiction of equations of echolon form"}
		}
		// test one bit set
		firstBitAt := slices.Index(left, 1)
		secondBitAt := slices.Index(left[firstBitAt+1:], 1)
		if secondBitAt == -1 {
			// Only one bit set, we have row with solution
			val := 0
			for _, b := range right {
				val <<= 1
				if b == 1 {
					val += 1
				}
			}
			sol[firstBitAt] = val
			countSol++
		}
	}

	if countSol != len(sol) {
		err = &XorSatSolveError{"Incomplete solution returned"}
	}
	return sol, err
}

// GeneralSolutionFromRref determine a general solution of a linear system of equations.
// given as an augmented coefficient BitMatrix which is in row reduced echolon form
// with rightHandColumns right sides.
// The general solution of a linear mapping consists of a partial solution and
// a homogenous solution, see https://mml-book.github.io/book/mml-book.pdf p.27
// The result is a vetor of the particular solution and an array of the vectors
// of the homogenous solution. This is the base of the null space of the linear
// mapping. The vector of the particular solution for each variable a value between
// 0 and 2**rightHandColumns-1. In the vector of the particular solution
// -1 is returned for each variable of the mapping used as free variable of the
// homogenous solution.
// Maximum value of rightHandColumns supported is bits.UintSize - 1
// The error is set on invalid input.
func (bm *BitMatrix) GeneralSolutionFromRref(rightHandColumns int) (particular []int, nullSpace [][]uint8, err error) {
	if rightHandColumns < 0 {
		return particular, nullSpace, &XorSatSolveError{"Negative count of values on right side"}
	}
	if rightHandColumns > bits.UintSize-1 { // bit len of int
		msg := fmt.Sprintf("Right hand columns = %v to big for int on this processor", rightHandColumns)
		return particular, nullSpace, &XorSatSolveError{msg}
	}

	rref := *bm
	lines := len(rref)
	if lines == 0 {
		return particular, nullSpace, &XorSatSolveError{"Given BitMatrix has no elements"}
	}
	// check row length, need to be bigger as count of rows + bits on right side
	columnCount := len(rref[0])
	if columnCount < rightHandColumns+lines {
		msg := fmt.Sprintf("Row length = %v to short for matrix with "+
			"%v lines and %v right hand columns", columnCount, lines, rightHandColumns)
		return particular, nullSpace, &XorSatSolveError{msg}
	}

	// size of square system matrix
	matSize := columnCount - rightHandColumns

	// Tracking pivot positions
	isPivot := make([]bool, matSize)
	pivotToRow := make(map[int]int, lines)
	pivotRow := make([]int, 0, lines)

	// Identify pivot columns
	currentRow := 0
	countSol := 0
	fmt.Println("lines", lines, "columnCount", columnCount, "rightHandColumns", rightHandColumns, "rref", rref)
	for c := 0; c < matSize; c++ {
		if currentRow < lines && rref[currentRow][c] == 1 {
			isFirst := true
			// verify all other collumns are zero
			for i := 0; i < c; i++ {
				if rref[currentRow][i] != 0 {
					isFirst = false
					break // no pivot line
				}
			}
			if isFirst {
				isPivot[c] = true
				pivotToRow[c] = currentRow
				//pivotRow[currentRow] = c
				pivotRow = append(pivotRow, c)
				countSol++
			}
			currentRow++
		}
	}

	if lines != len(pivotToRow) {
		msg := fmt.Sprintf("Contradiction of equations of echolon form")
		return particular, nullSpace, &XorSatSolveError{msg}
	}

	// Compute particular solution
	if rightHandColumns != 0 {
		// we can compute a particular solution
		// Preset solution to unknown
		particular = make([]int, matSize)
		for i := range particular {
			particular[i] = -1
		}
		fmt.Println("pivot is", isPivot, "toRow", pivotToRow, "row", pivotRow)
		for i, row := range rref {
			right := row[matSize:]
			val := 0
			for j := range rightHandColumns {
				val <<= 1
				if right[j] == 1 {
					val += 1
				}
			}
			particular[pivotRow[i]] = val
		}
	}

	// Create array of collumns of free variables
	var freeCols []int
	for c := range matSize {
		if !isPivot[c] {
			freeCols = append(freeCols, c)
		}
	}

	nullSpaceSize := matSize - countSol
	if nullSpaceSize == 0 {
		// trivial kernel (zero vector only), trivial vector space
		nullSpace = make([][]uint8, 0, 1)
		nullSpace = append(nullSpace, make([]uint8, matSize))
	} else {
		// we need to compute the nullSpace
		nullSpace = make([][]uint8, 0, nullSpaceSize)
		for _, freeCol := range freeCols {
			vector := make([]uint8, matSize)
			vector[freeCol] = 1 // Identity matrix component I_{n-r}
			for i := range matSize {
				if isPivot[i] {
					r := pivotToRow[i]
					vector[i] = rref[r][freeCol]
				}
			}
			nullSpace = append(nullSpace, vector)
		}
	}

	return particular, nullSpace, err
}

/*
// XorSatSolve return solution of a xor-sat problem given as bm, for mr symbols
// on right side. Solution vector values are between -1 and 1<<(mr-1).
// The error Partial solution returned is returned if any variable cannot
// computed, value is -1. The rank is returned too.
// If there are contradicting equations, error is set to "Contradiction of equations of BitMatrix".
// If not all variables are determined, error is set to "Partial solution returned".
func (bm *BitMatrix) XorSatSolve(mr int) ([]int, int, error) {
	rank, ok := bm.RowReducedEcholonForm(mr)
	if !ok {
		return nil, 0, &XorSatSolveError{"Contradiction of equations of BitMatrix"}
	}
	sol, err := bm.SolutionFromRref(mr)
	return sol, rank, err
}
*/
