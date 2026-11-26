// Copyright 2024, 2026 Ralf Poeppel. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements vectors and matrices of bits of arbitrary size.

package gf2vs

import (
	"fmt"
	"math/bits"
	"slices"
)

// BitVector the type of a bit vector.
// We use an one-dimensional array of uint8, as we only have values 0 and 1.
type BitVector []uint8

// NewBitVector return the representation of val as a bit vector.
func NewBitVector(val uint) *BitVector {
	bvs := make(BitVector, 0, bits.UintSize)
	i := 0
	for val > 0 {
		bvs = append(bvs, uint8(val%2))
		val >>= 1
		i++
	}
	bvs = bvs[0:i]
	slices.Reverse(bvs)
	return &bvs
}

// String returns string representation of the vector.
func (bv *BitVector) String() (str string) {
	symbols := []string{"0", "1"} // map value tor string, we suppot only values 0 and 1
	str += "["
	for i, b := range *bv {
		if i != 0 {
			str += " "
		}
		str += symbols[b]
	}
	str += "]"
	return
}

// Val returns the uint representation of bv.
// If bv cannot be represented in a uint, the function will panic.
func (bv *BitVector) Val() (val uint) {
	if len(*bv) > bits.UintSize {
		panic(fmt.Sprintf("%v cannot be represented in a uint", bv))
	}
	for _, b := range *bv {
		val <<= 1
		val += uint(b)
	}
	return val
}

// GF2Vector return the representation of a bit vector as vector of the vector space with dim n
func (bv *BitVector) GF2Vector(s *GF2VectorSpace) *GF2Vector {
	return s.NewGF2Vector(bv.Val())
}

// BitMatrix the type of a bit matrix.
// We use a 2-dimensional array of uint8, as we only have values 0 an 1.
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

// LinearSystemError holds the error messages if the system has no solution.
type LinearSystemError struct {
	What string
}

// Error return the error messages as string.
func (e *LinearSystemError) Error() string {
	return fmt.Sprint(e.What)
}

// systemValuesForRref verify we can compute a row reduced echolon form and return the system values
// or an error.
func (bm *BitMatrix) systemValuesForRref(rightHandColumns int) (lines, columnCount int, err error) {
	lines = len((*bm))
	if lines == 0 {
		return 0, 0, &LinearSystemError{"given BitMatrix has no elements"}
	}
	if rightHandColumns < 0 {
		return 0, 0, &LinearSystemError{"negative count of values on right side"}
	}
	if rightHandColumns > bits.UintSize-1 { // bit len of int
		msg := fmt.Sprintf("right hand columns = %v to big for int on this processor", rightHandColumns)
		return 0, 0, &LinearSystemError{msg}
	}

	columnCount = len((*bm)[0])

	return
}

// RowReducedEcholonForm convert a binary matrix to row reduced echolon form,
// and return the rank of the matrix, for rightHandColumns bits on right side.
// Zero lines at the end are not trimmed from the matrix.
// If last line has only values on right side we have a contradiction,
// the corresponding linear system of equations has no solution, ok will be false,
// rank is last valid line of matrix.
func (bm *BitMatrix) RowReducedEcholonForm(rightHandColumns int) (rank int, ok bool, err error) {
	lines, columnCount, err := bm.systemValuesForRref(rightHandColumns)
	if err != nil {
		return 0, false, err
	}

	// iterate over lines of system
	pivotRow := 0
	pivotColumn := 0
	for row := range lines {
		// search pivot row, next row with a 1 on the left, start with current row
		pivotRow = row
		pivotFound := false
		for j := pivotColumn; j < columnCount; j++ {
			for i := pivotRow; i < lines; i++ {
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
		if pivotColumn >= columnCount-rightHandColumns {
			// left side is 0, right > 0, contradiction
			return pivotRow, false, nil
		}

		// was a pivot found
		if !pivotFound {
			// no pivot found, remaining rows are zero rows
			// rank equals pivotRow, we are done
			(*bm) = (*bm)[:pivotRow]
			return pivotRow, true, nil
		}

		// do we need to swap
		if pivotRow != row {
			(*bm)[pivotRow], (*bm)[row] = (*bm)[row], (*bm)[pivotRow]
		}

		// add row to all remaining rows
		for i := row + 1; i < lines; i++ {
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

	// rank is pivotRow + 1
	return pivotRow + 1, true, nil
}

// systemValuesforSolution verify we can compute a solution and return the system values or an error.
func (bm *BitMatrix) systemValuesforSolution(rightHandColumns int) (lines, matSize int, err error) {
	// the same errors as for row reduced echolon form can occur
	lines, columnCount, err := bm.systemValuesForRref(rightHandColumns)
	if err != nil {
		return
	}

	// remove empty lines at end
	zeroRow := make([]uint8, columnCount)
	for i := range lines - 1 {
		if slices.Equal(zeroRow, (*bm)[lines-1-i]) {
			lines--
		}
	}
	(*bm) = (*bm)[:lines]

	// size of square system matrix
	matSize = columnCount - rightHandColumns

	// check matrix size
	if matSize < rightHandColumns {
		msg := fmt.Sprintf("system has %v variables, not sufficient for %v right hand values",
			matSize, rightHandColumns)
		return 0, 0, &LinearSystemError{msg}
	}
	if matSize < lines {
		msg := fmt.Sprintf("system of size %v is overdetermined with %v lines", matSize, lines)
		return 0, 0, &LinearSystemError{msg}
	}

	return
}

// GeneralSolutionFromRref determine a general solution of a linear system of equations.
// given as an augmented coefficient BitMatrix in row reduced echolon form
// with rightHandColumns right sides.
// The general solution of a linear mapping consists of a partial solution and
// a homogenous solution, see https://mml-book.github.io/book/mml-book.pdf p.27.
// The result is a vetor of the particular solution and an array of the vectors
// of the homogenous solution. This is the base of the null space of the linear
// mapping. The vector of the particular solution has a value between
// -1 and 2**rightHandColumns-1 for each variable. The value of -1 is returned
// for unknown variables. These are the free variables of the homogenous solution.
// In this case the error "incomplete solution" is returned too.
// If a line has only on the right hand side values other than zero, the
// error is set to "contradiction of equations of echolon form".
// Maximum value of rightHandColumns supported is bits.UintSize - 1
// Other errors are set on invalid input, see func systemValuesForSolution.
func (bm *BitMatrix) GeneralSolutionFromRref(rightHandColumns int) (particular []int, nullSpace [][]uint8, err error) {
	lines, matSize, err := bm.systemValuesforSolution(rightHandColumns)
	if err != nil {
		return particular, nullSpace, err
	}

	// tracking pivot positions
	isPivot := make([]bool, matSize)
	pivotToRow := make(map[int]int, lines)
	pivotRow := make([]int, 0, lines)

	// identify pivot columns
	currentRow := 0
	for j := 0; j < matSize; j++ {
		if currentRow < lines && (*bm)[currentRow][j] == 1 {
			isFirst := true
			// verify all other collumns are zero
			for k := 0; k < j; k++ {
				if (*bm)[currentRow][k] != 0 {
					isFirst = false
					break // no pivot line
				}
			}
			if isFirst {
				isPivot[j] = true
				pivotToRow[j] = currentRow
				pivotRow = append(pivotRow, j)
			}
			currentRow++
		}
	}

	// check for contradiction
	if lines > len(pivotToRow) {
		msg := fmt.Sprintf("contradiction of equations of echolon form")
		return particular, nullSpace, &LinearSystemError{msg}
	}

	// compute particular solution
	countSol := 0
	// preset solution to unknown
	particular = make([]int, matSize)
	for i := range particular {
		particular[i] = -1
	}
	// for a particular solution we need rightHandColumns
	if rightHandColumns != 0 {
		for i, row := range *bm {
			right := row[matSize:]
			val := 0
			for j := range rightHandColumns {
				val <<= 1
				if right[j] == 1 {
					val += 1
				}
			}
			particular[pivotRow[i]] = val
			countSol++
		}
	}

	// compute null space
	nullSpaceSize := matSize - countSol
	if nullSpaceSize == 0 {
		// trivial kernel (zero vector only), trivial vector space
		nullSpace = make([][]uint8, 0, 1)
		nullSpace = append(nullSpace, make([]uint8, matSize))
	} else {
		// we need to compute the nullSpace
		nullSpace = make([][]uint8, 0, nullSpaceSize)
		for col := range matSize {
			// only columns without solution add to the nullspace
			if particular[col] == -1 {
				nullSpaceVector := make([]uint8, matSize)
				nullSpaceVector[col] = 1 // Identity matrix component I_{n-r}
				for i := range matSize {
					// copy column values of pivot rows only
					if isPivot[i] {
						r := pivotToRow[i]
						nullSpaceVector[i] = (*bm)[r][col]
					}
				}
				nullSpace = append(nullSpace, nullSpaceVector)
			}
		}
	}

	// error if not a solution of all variables
	if countSol != matSize {
		err = &LinearSystemError{"incomplete solution returned"}
	}
	return particular, nullSpace, err
}

// XorSatSolve return solution of a linear system of equations, a xor-sat problem given
// as a bit matrix with rightHandColumns symbols on right side.
// Solution vector values are between -1 and 1<<(rightHandColumns-1).
// The error Partial solution returned is returned if any variable is not
// computed. Its value is -1. The rank is returned too.
// If not all variables are determined, error is set to "Incomplete solution returned".
// If there are contradicting equations, error is set to "Contradiction of equations of BitMatrix".
func (bm *BitMatrix) XorSatSolve(rightHandColumns int) (int, []int, [][]uint8, error) {
	rank, _, err := bm.RowReducedEcholonForm(rightHandColumns)
	if err != nil {
		return 0, nil, nil, err
	}
	particular, nullspace, err := bm.GeneralSolutionFromRref(rightHandColumns)
	return rank, particular, nullspace, err
}
