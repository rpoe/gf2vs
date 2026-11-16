// Ralf Poeppel, 2026
//
// This file implements matrices of bits of arbitrary size.

package gf2vs

import (
	"fmt"
	"math/bits"
	"slices"
)

// BitVector a array of bits
// We use an array of uint8 as we only have values 0 an 1.
type BitVector []uint8

// BitMatrix the type of a bit matrix.
// We use a 2-dimensional array of uint8 as we only have values 0 an 1.
type BitMatrix [][]uint8

// Uint64 returns the uint64 representation of x.
// If x cannot be represented in a uint64 an exception is raised.
// bv[0] is the most signigficant bit.
// Signature is same as math/big/Uint64.
func (bv *BitVector) Uint64() (val uint64) {
	for _, b := range *bv {
		val <<= 1
		if b == 1 {
			val += 1
		}
	}
	return val
}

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

/*

// LeftRightSplitter a closure which splits a big.Int x in left and right,
// and right has the size of mr bits.
func LeftRightSplitter(mr int) func(x *big.Int) (*big.Int, *big.Int) {
	if mr == 0 {
		return func(x *big.Int) (*big.Int, *big.Int) {
			return x, big.NewInt(0)
		}
	}
	maxR := 2<<(mr-1) - 1
	mask := big.NewInt(int64(maxR))
	return func(x *big.Int) (*big.Int, *big.Int) {
		right := big.NewInt(0).And(x, mask)
		left := big.NewInt(0).AndNot(x, mask)
		return left, right
	}
}
*/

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

	ln := len(*bm)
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

	// preset solution to unknown
	countSol := 0
	sol = make([]int, columnCount-mr)
	for i := range sol {
		sol[i] = -1
	}

	columnsLeft := columnCount - mr
	leftZero := make([]uint8, columnsLeft)
	for _, r := range *bm {
		left := r[:columnsLeft]
		right := r[columnsLeft:]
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

/*
// GeneralSolutionFromRref determine a general solution of a linear system of equations.
// given as an augmented coefficient BitMatrix which is in row reduced echolon form
// with mr right sides.
// The general solution of a linear mapping consists of a partial solution and
// a homogenous solution, see https://mml-book.github.io/book/mml-book.pdf p.27
// The result is a vetor of the particular solution and an array of the vectors
// of the homogenous solution. This is the base of the null space of the linear
// mapping. The vector of the particular solution for each variable a value between
// -1 and 2**mr-1. The value may be 0.
// -1 is returned for each variable of the mapping used as free variable of the
// homogenous solution.
// Maximum value of mr supported is bits.UintSize - 1
// The error is set on invalid input.
func (bm *BitMatrix) GeneralSolutionFromRref(mr int) (particular []int, nullSpace [][]int, err error) {
	if mr < 0 {
		return particular, nullSpace, &XorSatSolveError{"Negative count of values on right side"}
	}
	if mr > bits.UintSize-1 { // bit len of int
		msg := fmt.Sprintf("#right:mr=%v to big for int on this processor", mr)
		return particular, nullSpace, &XorSatSolveError{msg}
	}

	rref := *bm
	ln := len(rref)
	if ln == 0 {
		return particular, nullSpace, &XorSatSolveError{"Given BitMatrix has no elements"}
	}
	// check row length, need to be bigger as count of rows + bits on right side
	rowlen := rref[0].BitLen()
	if rowlen < mr+ln {
		msg := fmt.Sprintf("Row length=%v to short, "+
			"#rows:ln=%v, #right:mr=%v", rowlen, ln, mr)
		return particular, nullSpace, &XorSatSolveError{msg}
	}

	// size of square system matrix
	matSize := rowlen - mr
	// preset particular solution to unknown
	particular = make([]int, matSize)
	for i := range particular {
		particular[i] = -1
	}


	// Tracking pivot positions
	isPivot := make([]bool, matSize)
	pivotToRow := make(map[int]int)


	// 1. Identify pivot columns
	currentRow := 0
	countSol := 0
	for c := 0; c < matSize; c++ {
		if currentRow < ln && rref[currentRow].Bit(rowlen -c - 1) == 1 {
			isFirst := true
			// verify all other collumns are zero
			for i := 0; i < c; i++ {
				if rref[currentRow].Bit(rowlen-i -1) != 0 {
					isFirst = false
					break // no pivot line
				}
			}
			if isFirst {
				isPivot[c] = true
				pivotToRow[c] = currentRow
				currentRow++
				countSol++
			}
		}
	}


//	// Bit vector with value 0 for comparisons
//	zero := big.NewInt(0)
//	one := big.NewInt(1)
//	countSol := 0
//	lrSplitter := LeftRightSplitter(mr)
//	for i, r := range *bm {
//		left, right := lrSplitter(r)
//		compare := left.Cmp(zero)
//		// test on contradiction
//		if compare == 0 {
//			return []int{}, nullSpace, &XorSatSolveError{"Contradiction of equations of echolon form"}
//		}
//		// TODO we only need to check the pivot bit is set and need to ignore the other bits
//		// test pivot bit set, see
//		// https://graphics.stanford.edu/~seander/bithacks.html#DetermineIfPowerOf2
//		// (r > 0) && ((r & (r - 1)) == 0)
//		if left.Cmp(zero) > 0 {
//			leftm1 := (big.NewInt(0)).Sub(left, one)
//			leftam1 := (big.NewInt(0)).And(left, leftm1)
//			if leftam1.Cmp(zero) == 0 {
//				pivotCol := rowlen - r.BitLen()
//				particular[pivotCol] = int(right.Int64()) // no overflow as mr is limited
//				countSol++
//				isPivot[pivotCol] = true
//				pivotToRow[pivotCol] = i
//			}
//		}
//	}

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
		nullSpace = make([][]int, 0, 1)
		nullSpace = append(nullSpace, make([]int, matSize))
	} else {
		// we need to compute the nullSpace
		nullSpace = make([][]int, 0, nullSpaceSize)
		for _, freeCol := range freeCols {
			vector := make([]int, matSize)
			vector[freeCol] = 1 // Identity matrix component I_{n-r}
			for i := range matSize {
				if isPivot[i] {
					r := pivotToRow[i]
					vector[i] = int(rref[r].Bit(rowlen - freeCol - 1))
				}
			}
			nullSpace = append(nullSpace, vector)
		}
	}

	return particular, nullSpace, err
}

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
