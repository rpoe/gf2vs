// Copyright 2024, 2026 Ralf Poeppel. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gf2vs

import (
	"fmt"
	"testing"
)

// bitVectorTestCases common testcase for multiple tests.
var bitVectorTestCases = []struct {
	bv  BitVector
	str string
	val uint
	sp  uint
	vec string
}{
	{BitVector{1, 0}, "[1 0]", 2, 4, "0010"},
	{BitVector{1, 0, 0, 1}, "[1 0 0 1]", 9, 5, "01001"},
	{BitVector{1, 0, 1, 0, 1, 1}, "[1 0 1 0 1 1]", 43, 6, "101011"},
}

func TestBitVectorNew(t *testing.T) {
	for _, c := range bitVectorTestCases {
		bv := NewBitVector(c.val)
		str := bv.String()
		if str != c.str {
			t.Errorf("NewBitVector(%v) =\n%v, want\n%v", c.val, bv, c.str)
		}
	}
}

func TestBitVectorString(t *testing.T) {
	for _, c := range bitVectorTestCases {
		got := c.bv.String()
		if got != c.str {
			t.Errorf("%v.String() =\n%v, want\n%v", c.bv, got, c.str)
		}
	}
}

func TestBitVectorVal(t *testing.T) {
	for _, c := range bitVectorTestCases {
		got := c.bv.Val()
		if got != c.val {
			t.Errorf("%v.Uint() =\n%v, want\n%v", c.bv, got, c.str)
		}
	}
}

func TestBitVectorGF2Vector(t *testing.T) {
	for _, c := range bitVectorTestCases {
		sp := NewGF2VectorSpace(c.sp)
		v := sp.NewGF2Vector(c.val)
		got := fmt.Sprint(v)
		if got != c.vec {
			t.Errorf("%v.GF2Vector(%v) = %v, want %v", c.sp, c.val, got, c.vec)
		}
	}
}

func TestBitMatrixString(t *testing.T) {
	cases := []struct {
		bm   BitMatrix
		want string
	}{
		{BitMatrix{{1, 0}},
			"1 0"},
		{BitMatrix{{1, 0}, {0, 1}},
			"1 0\n0 1"},
		{BitMatrix{{1, 0, 1}, {0, 1, 1}},
			"1 0 1\n0 1 1"},
	}
	for _, c := range cases {
		got := c.bm.String()
		if got != c.want {
			t.Errorf("%v.String() =\n%v, want\n%v", c.bm, got, c.want)
		}
	}
}

// Common test case for functions used to compute the solution set of a linear system of bit equations
type LinearSystemTestCase struct {
	system          BitMatrix
	rhCols          int
	rref            BitMatrix
	rank            int
	noContradiction bool
	rrefErr         bool
	particular      []int
	nullSpace       [][]uint8
	werr            string
}

var linearSystemCases = []LinearSystemTestCase{
	{BitMatrix{}, -1, BitMatrix{}, 0, false, true, []int{}, [][]uint8{},
		"given BitMatrix has no elements"},
	{BitMatrix{}, 0, BitMatrix{}, 0, false, true, []int{}, [][]uint8{},
		"given BitMatrix has no elements"},
	{BitMatrix{{1}}, 1, BitMatrix{{1}}, 0, false, false, []int{}, [][]uint8{},
		"system has 0 variables, not sufficient for 1 right hand values"},
	{BitMatrix{{1}}, 2, BitMatrix{{1}}, 0, false, false, []int{}, [][]uint8{},
		"system has -1 variables, not sufficient for 2 right hand values"},
	{BitMatrix{{1}}, 0, BitMatrix{{1}}, 1, true, false, []int{-1}, [][]uint8{{1}},
		"incomplete solution returned"},
	{BitMatrix{{1, 1}}, 1, BitMatrix{{1, 1}}, 1, true, true, []int{1}, [][]uint8{{0}}, ""},
	// one line test
	{BitMatrix{{1, 1}}, 0, BitMatrix{{1, 1}}, 1, true, false,
		[]int{-1, -1}, [][]uint8{{1, 0}, {1, 1}},
		"incomplete solution returned"},
	// no particular solution, right side is 0
	{BitMatrix{{0, 1}, {1, 0}}, 0, BitMatrix{{1, 0}, {0, 1}}, 2, true, false,
		[]int{-1, -1}, [][]uint8{{1, 0}, {0, 1}},
		"incomplete solution returned"},
	{BitMatrix{{0, 1}, {1, 1}}, 0, BitMatrix{{1, 0}, {0, 1}}, 2, true, false,
		[]int{-1, -1}, [][]uint8{{1, 0}, {0, 1}},
		"incomplete solution returned"},
	{BitMatrix{{1, 1}, {0, 1}}, 0, BitMatrix{{1, 0}, {0, 1}}, 2, true, false,
		[]int{-1, -1}, [][]uint8{{1, 0}, {0, 1}},
		"incomplete solution returned"},
	{BitMatrix{{0, 1}, {1, 0}}, 1, BitMatrix{{1, 0}, {0, 1}}, 1, false, false,
		[]int{}, [][]uint8{},
		"system of size 1 is overdetermined with 2 lines"},
	{BitMatrix{{0, 1}, {1, 0}}, 2, BitMatrix{{0, 1}, {1, 0}}, 1, false, false,
		[]int{}, [][]uint8{},
		"system has 0 variables, not sufficient for 2 right hand values"},
	{BitMatrix{{1, 0, 0}, {1, 0, 1}}, 0, BitMatrix{{1, 0, 0}, {0, 0, 1}}, 2, true, false,
		[]int{-1, -1, -1}, [][]uint8{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
		"incomplete solution returned"},
	{BitMatrix{{0, 0, 1}, {0, 1, 1}, {1, 1, 1}}, 0, BitMatrix{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, 3, true, false,
		[]int{-1, -1, -1}, [][]uint8{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
		"incomplete solution returned"},
	// Inverse of 2x2 Matrix
	{BitMatrix{
		{1, 0, 1, 0},
		{0, 1, 0, 1},
	}, 2, BitMatrix{
		{1, 0, 1, 0},
		{0, 1, 0, 1},
	}, 2, true, true,
		[]int{2, 1}, [][]uint8{{0, 0}}, ""},
	{BitMatrix{
		{1, 0, 1, 0},
		{1, 1, 0, 1},
	}, 2, BitMatrix{
		{1, 0, 1, 0},
		{0, 1, 1, 1},
	}, 2, true, true,
		[]int{2, 3}, [][]uint8{{0, 0}}, ""},
	{BitMatrix{
		{1, 1, 1, 0},
		{0, 1, 0, 1},
	}, 2, BitMatrix{
		{1, 0, 1, 1},
		{0, 1, 0, 1},
	}, 2, true, true,
		[]int{3, 1}, [][]uint8{{0, 0}}, ""},
	{BitMatrix{
		{0, 1, 1, 0},
		{1, 0, 0, 1},
	}, 2, BitMatrix{
		{1, 0, 0, 1},
		{0, 1, 1, 0},
	}, 2, true, true,
		[]int{1, 2}, [][]uint8{{0, 0}}, ""},
	{BitMatrix{
		{1, 1, 1, 0},
		{1, 0, 0, 1},
	}, 2, BitMatrix{
		{1, 0, 0, 1},
		{0, 1, 1, 1},
	}, 2, true, true,
		[]int{1, 3}, [][]uint8{{0, 0}}, ""},
	{BitMatrix{
		{0, 1, 1, 0},
		{1, 1, 0, 1},
	}, 2, BitMatrix{
		{1, 0, 1, 1},
		{0, 1, 1, 0},
	}, 2, true, true,
		[]int{3, 2}, [][]uint8{{0, 0}}, "",
	},
	{BitMatrix{
		{1, 0, 0, 1},
		{0, 1, 0, 0},
		{1, 1, 0, 1},
	}, 1, BitMatrix{
		{1, 0, 0, 1},
		{0, 1, 0, 0}}, 2, true, false,
		[]int{1, 0, -1}, [][]uint8{{0, 0, 1}},
		"incomplete solution returned",
	},
	// example on 2024-06-01 from
	// https://en.wikipedia.org/w/index.php?title=Boolean_satisfiability_problem&oldid=1219369085
	// Associated coefficient matrix
	//
	// a	b	c	d		line
	//
	// 1	0	1	1	1	A
	// 0	1	1	1	0	B
	// 1	1	0	1	0	C
	// 1	1	1	0	1	D
	//
	// diagonal form is
	//
	// a	b	c	d		line
	//
	// 1	0	0	0	0	A
	// 0	1	0	0	1	B
	// 0	0	1	0	0	C
	// 0	0	0	1	1	D
	{
		BitMatrix{
			{1, 0, 1, 1, 1},
			{0, 1, 1, 1, 0},
			{1, 1, 0, 1, 0},
			{1, 1, 1, 0, 1}}, 1,
		BitMatrix{
			{1, 0, 0, 0, 0},
			{0, 1, 0, 0, 1},
			{0, 0, 1, 0, 0},
			{0, 0, 0, 1, 1}}, 4, true, true,
		[]int{0, 1, 0, 1}, [][]uint8{{0, 0, 0, 0}}, "",
	},
	// on 2026-03-25 from https://en.wikipedia.org/w/index.php?title=XOR-SAT&oldid=1322926005
	// original version
	{
		BitMatrix{
			{1, 1, 0, 1, 0},
			{0, 1, 1, 1, 0},
			{1, 1, 1, 0, 0},
			{1, 1, 0, 1, 1},
			{0, 0, 1, 1, 0},
		}, 1,
		BitMatrix{
			{1, 0, 0, 1, 0},
			{0, 1, 0, 0, 0},
			{0, 0, 1, 1, 0},
			{0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0},
		}, 3, false, false,
		[]int{}, [][]uint8{}, "contradiction of equations of echelon form",
	},
	// linear dependent line added
	{
		BitMatrix{
			{1, 1, 0, 1, 0},
			{0, 1, 1, 1, 0},
			{1, 1, 1, 0, 0},
			{1, 1, 0, 1, 1},
			{0, 0, 1, 1, 0},
		}, 1,
		BitMatrix{
			{1, 0, 0, 1, 0},
			{0, 1, 0, 0, 0},
			{0, 0, 1, 1, 0},
			{0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0},
		}, 3, false, false,
		[]int{}, [][]uint8{}, "contradiction of equations of echelon form",
	},
	// multiple solutions
	{
		BitMatrix{
			{1, 0, 1, 0, 1},
			{0, 1, 0, 0, 1},
			{1, 1, 0, 1, 1},
			{1, 1, 1, 0, 0},
		}, 1,
		BitMatrix{
			{1, 0, 0, 1, 0},
			{0, 1, 0, 0, 1},
			{0, 0, 1, 1, 1},
		}, 3, true, false,
		[]int{0, 1, 1, -1}, [][]uint8{{1, 0, 1, 1}}, "incomplete solution returned",
	},
	// solvable version
	{
		BitMatrix{
			{1, 0, 0, 1, 0},
			{0, 1, 1, 0, 1},
			{1, 1, 0, 1, 0},
		}, 2,
		BitMatrix{
			{1, 0, 0, 1, 0},
			{0, 1, 0, 0, 0},
			{0, 0, 1, 0, 1},
		}, 3, true, true,
		[]int{2, 0, 1}, [][]uint8{{0, 0, 0}}, "",
	},
	// solution not a power of two
	{
		BitMatrix{
			{1, 1, 0, 0, 1},
			{0, 1, 1, 1, 0},
			{1, 1, 1, 0, 0},
		}, 2,
		BitMatrix{
			{1, 0, 0, 1, 0},
			{0, 1, 0, 1, 1},
			{0, 0, 1, 0, 1},
		}, 3, true, true,
		[]int{2, 3, 1}, [][]uint8{{0, 0, 0}}, "",
	},
	// example Gauss3Bits.txt
	{
		BitMatrix{
			{1, 1, 0, 0, 0, 1, 1, 0},
			{0, 0, 1, 0, 0, 1, 0, 0},
			{0, 0, 0, 1, 1, 0, 1, 1},
			{0, 0, 1, 1, 0, 1, 1, 0},
			{1, 0, 0, 0, 0, 0, 1, 0},
			{0, 1, 0, 0, 1, 1, 0, 1},
		}, 3,
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 1, 0},
			{0, 1, 0, 0, 0, 1, 0, 0},
			{0, 0, 1, 0, 0, 1, 0, 0},
			{0, 0, 0, 1, 0, 0, 1, 0},
			{0, 0, 0, 0, 1, 0, 0, 1},
		}, 5, true, true,
		[]int{2, 4, 4, 2, 1},
		[][]uint8{{0, 0, 0, 0, 0}}, "",
	},
	// example used in documentation
	{
		BitMatrix{
			{1, 0, 0, 1, 0, 0, 1, 1, 0},
			{0, 1, 1, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 1, 0, 0, 0, 1, 0},
			{1, 0, 0, 0, 1, 0, 1, 0, 1},
			{1, 1, 1, 1, 0, 0, 1, 1, 0},
			{1, 1, 1, 0, 1, 0, 1, 0, 1},
		}, 3,
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 1, 1, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 1},
		}, 4, true, false,
		[]int{4, 0, -1, 2, 1, -1},
		[][]uint8{{0, 1, 1, 0, 0, 0},
			{0, 0, 0, 0, 0, 1}},
		"incomplete solution returned",
	},
	{
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 1, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 1},
		}, 3,
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 1, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 1},
		}, 4, true, false,
		[]int{4, 0, -1, 2, 1, -1},
		[][]uint8{{0, 0, 1, 0, 0, 0},
			{0, 0, 0, 0, 0, 1}},
		"incomplete solution returned",
	},
	{
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 1, 0, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 0, 1, 0, 0, 0},
		}, 3,
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 1, 0, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 0, 1, 0, 0, 0},
		}, 4, true, false,
		[]int{4, 1, -1, 2, -1, 0},
		[][]uint8{{0, 0, 1, 0, 0, 0},
			{0, 0, 0, 0, 1, 0}},
		"incomplete solution returned",
	},
	// 2 rows missing
	{
		BitMatrix{
			{1, 0, 0, 0, 0, 1, 0, 0},
			{0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 1, 0, 0, 0, 1},
		}, 3,

		BitMatrix{
			{1, 0, 0, 0, 0, 1, 0, 0},
			{0, 0, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 1, 0, 0, 0, 1},
		}, 3, true, false,
		[]int{4, -1, 2, 1, -1},
		[][]uint8{{0, 1, 0, 0, 0},
			{0, 0, 0, 0, 1}},
		"incomplete solution returned",
	},
	{
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
			{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0},
		}, 4,
		BitMatrix{
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
			{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0},
		}, 8, true, false,
		[]int{8, 4, 2, 4, -1, -1, -1, 8, -1, -1, -1, 2, 1, 8, -1},
		[][]uint8{
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		}, "incomplete solution returned",
	},
	{
		BitMatrix{
			{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			{1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1},
		}, 0,
		BitMatrix{
			{1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1},
			{0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0},
		}, 2, true, false,
		[]int{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			-1, -1, -1, -1, -1, -1, -1},
		[][]uint8{{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0},
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}},
		"incomplete solution returned",
	},
}

func TestReducedRowEchelonForm(t *testing.T) {
	for _, c := range linearSystemCases {
		cinstr := c.system.String()
		rank, ok, err := c.system.ReducedRowEchelonForm(c.rhCols)
		sgot := c.system.String()
		swant := c.rref.String()
		werr := c.werr
		if !c.rrefErr {
			// No error from ReducedRowEchelonForm, but from the other functions
			werr = ""
		}
		if (len(werr) == 0) != (err == nil) ||
			len(werr) != 0 && c.werr != err.Error() ||
			sgot != swant || rank != c.rank || ok != c.noContradiction {
			//if sgot != swant || rank != c.rank || ok != c.noContradiction {
			t.Errorf("\n%v.ReducedRowEchelonForm(%v) == %v, %v\n%v\n%v\nwant %v, %v\n%v\n%v",
				cinstr, c.rhCols, rank, ok, sgot, err,
				c.rank, c.noContradiction, swant, c.werr)
		}
	}
}

func TestGeneralSolutionFromRref(t *testing.T) {
	for _, c := range linearSystemCases {
		cRrefStr := c.rref.String()
		gotParticular, gotNullSpace, err := c.rref.GeneralSolutionFromRref(c.rhCols)
		if (len(c.werr) == 0) != (err == nil) ||
			len(c.werr) != 0 && c.werr != err.Error() ||
			fmt.Sprint(gotParticular) != fmt.Sprint(c.particular) ||
			fmt.Sprint(gotNullSpace) != fmt.Sprint(c.nullSpace) {
			t.Errorf("\n%v.GeneralSolutionFromRref(%v) == \n"+
				"%v\n%v\n%v\nwant \n%v\n%v\n%v",
				cRrefStr, c.rhCols, gotParticular, gotNullSpace, err,
				c.particular, c.nullSpace, c.werr)
		}
	}
}

func TestXorSatSolve(t *testing.T) {
	for _, c := range linearSystemCases {
		cinstr := c.system.String()
		rank, gotParticular, gotNullSpace, err := c.system.XorSatSolve(c.rhCols)
		if (len(c.werr) == 0) != (err == nil) ||
			len(c.werr) != 0 && c.werr != err.Error() ||
			rank != c.rank ||
			fmt.Sprint(gotParticular) != fmt.Sprint(c.particular) ||
			fmt.Sprint(gotNullSpace) != fmt.Sprint(c.nullSpace) {
			t.Errorf("\n%v.XorSatSolve(%v) == %v\n"+
				"%v\n%v\n%v\nwant %v\n%v\n%v\n%v",
				cinstr, c.rhCols, rank, gotParticular, gotNullSpace, err,
				c.rank, c.particular, c.nullSpace, c.werr)
		}
	}
}
