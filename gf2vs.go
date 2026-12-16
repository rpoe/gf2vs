// Copyright 2024, 2026 Ralf Poeppel. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package gf2vs is implementing the type vector space of GF(2) the Galois Field of order 2.
// It is sometimes called bit array (also known as bit map, bit set, bit string, or bit vector).
// The vectors are defined as a special type.
// In addition to math/bits it implements functions of the vector space of a given size.
// Each vector is constraint to the vector space given at creation time.
// The operation complement has only meaning for a vector space of a dedicated size.
// The unit vectors are considered the basis of the vector space.
// There are functions for verifying is a vector a basis vector.
// The boolean operations and the vector operations are implemented.
// The count of ones is considered the norm of the vectors. It is the l_1 norm, or
// hamming weight of the vector. Some times this function is named popcount.
// It is the result of the scalar product. It deliveres the count of common bits of 2 vectors.
// Sub vector spaces are supported. Each set of vectors spans a sub vector space.
// If the size of the set equals the dimension of the subspace. The set is
// confined to a subspace. The func ProjectToOrthogonalComplement is projecting a set
// of vectors to the orthogonal complement of a supspace.
//
// There is no func Equal, as you can use reflect.DeepEqual
package gf2vs

import (
	"fmt"
	"math/bits"
)

/////////////////////////////////////// Types /////////////////////////////////

// GF2VectorSpace represents a vector space of size n over GF(2).
type GF2VectorSpace struct {
	dim  uint // dimension of the vector space
	ones uint // bitvector where all bit are set, no zeros as allways 0
}

// GF2VectorSubspace represents a vector subspace
type GF2VectorSubspace struct {
	*GF2VectorSpace      // embbed vector space, a subspace has a parent space
	subdim          uint // dimension of the vector subspace
	subones         uint // bitvector where all bit are set, null vector is shared between space and suspace
}

// GF2vector represents a vector in GF(2^n) a bitvector of len n,
// in a vector space of dim n.
type GF2Vector struct {
	sp  *GF2VectorSpace // the space of this vector
	val uint            // value of the vector
}

// GF2VectorSet a set of bit vectors
type GF2VectorSet []*GF2Vector

/////////////////////////////////////// GF2VectorSpace ////////////////////////

// NewGF2VectorSpace create a vector space of dimension n.
// Return a pointer, as only a pointer has a null value, but a struct not.
// Panic if n is out of range.
func NewGF2VectorSpace(n uint) *GF2VectorSpace {
	if n == 0 {
		return &GF2VectorSpace{n, n}
	}
	if n > bits.UintSize {
		panic(fmt.Sprintf("NewGF2VectorSpace(dim): dim = %v > %v = bits.UintSize", n, bits.UintSize))
	}

	ones := uint(1)
	for i := ones; i < n; i++ {
		ones <<= 1
		ones += 1
	}

	sp := GF2VectorSpace{n, ones}
	return &sp
}

// String returns a string representing
func (sp *GF2VectorSpace) String() string {
	return fmt.Sprintf("GF2vs{%v: %v}", sp.dim, sp.ones)
}

// NewGF2VectorSubspace create a sub vector space of sp with basis bits b as sub space
// Panic if b is not element of sp, b needs more bits in the space as dim.
func (sp *GF2VectorSpace) NewGF2VectorSubspace(b uint) *GF2VectorSubspace {
	zero := uint(0)
	if b == zero {
		// Nullspace
		return &GF2VectorSubspace{sp, zero, zero}
	}
	l := uint(bits.Len(b))
	if l > sp.dim {
		panic(fmt.Sprintf("NewGF2VectorSubspace(dim): vector %v not in space with dim = %v", b, sp.dim))
	}
	dim := uint(bits.OnesCount(b))
	return &GF2VectorSubspace{sp, dim, b}
}

// NewGF2Vector create a vector with value in vector space,
// value must be greater equal 0.
func (s *GF2VectorSpace) NewGF2Vector(value uint) *GF2Vector {
	zero := uint(0)
	if s.dim == zero {
		return &GF2Vector{s, zero}
	}
	vmx := (uint(1) << s.dim) - 1
	if value > vmx {
		panic(fmt.Sprintf("NewGF2Vector(value): value = %v > %v", value, vmx))
	}

	return &GF2Vector{s, value}
}

// NewGF2VectorSet return a set of vectors with the values given.
// If u has no members return zero subspace.
func (s *GF2VectorSpace) NewGF2VectorSet(u []uint) GF2VectorSet {
	if len(u) == 0 {
		// return empty set
		return GF2VectorSet{}
	}
	zero := uint(0)
	if s.dim == zero {
		if len(u) == 1 && u[0] == zero {
			// we have the zero subspace
			return GF2VectorSet{&GF2Vector{s, zero}}
		} else {
			// Only the zero space has dim zero
			panic(fmt.Sprintf("%v is not element of the vector space %v.", u, s))
		}
	}
	set := make([]*GF2Vector, len(u))
	for i, x := range u {
		set[i] = s.NewGF2Vector(x)
	}
	return set
}

// GF2Zeros return a GF2Vector where all bits are unset.
func (s *GF2VectorSpace) GF2Zeros() *GF2Vector {
	b := GF2Vector{s, 0}
	return &b
}

// GF2Ones return a GF2Vector where dim bits are set.
// This is the diagonal of the unit hyper cube of the vector space.
func (s *GF2VectorSpace) GF2Ones() *GF2Vector {
	return &GF2Vector{s, s.ones}
}

// GF2Diagonal returns the diagonal vector of the unit hypercube.
// Same vector as returned by GF2Ones
func (s *GF2VectorSpace) GF2Diagonal() *GF2Vector {
	return &GF2Vector{s, s.ones}
}

// GF2BasisVector return a GF2Vector representing the basis with index i.
// Panic if i is out of range.
func (s *GF2VectorSpace) GF2BasisVector(i uint) *GF2Vector {
	if i == 0 || s.dim < i {
		panic(fmt.Sprintf("GF2BasisVector(i): i = %v out of range [1, %v]", i, s.dim))
	}
	v := uint(1) << (i - 1)
	b := GF2Vector{s, v}
	return &b
}

// GF2VectorSpaceBasis return the set of basis vectors of s.
func (s *GF2VectorSpace) GF2VectorSpaceBasis() GF2VectorSet {
	set := make(GF2VectorSet, 0, s.dim)
	o := s.ones
	for o != 0 {
		b := bits.TrailingZeros(o)
		v := uint(1) << b
		set = append(set, s.NewGF2Vector(v))
		o -= v
	}
	return set
}

/////////////////////////////////////// GF2VectorSubspace /////////////////////

// String returns a string represention.
func (sp *GF2VectorSubspace) String() string {
	return fmt.Sprintf("GF2vss{%v, %v, %v}", sp.GF2VectorSpace, sp.subdim, sp.subones)
}

// NewGF2Vector not implemented, panic if accidently called.
// Vectors live only in a vector space not in a subspace.
func (sp *GF2VectorSubspace) NewGF2Vector(value uint) *GF2Vector {
	panic("not implemented")
	return nil
}

// GF2Ones return a GF2Vector where dim bits are set.
// This is the diagonal of the unit hyper cube of the vector space.
func (s *GF2VectorSubspace) GF2Ones() *GF2Vector {
	return &GF2Vector{s.GF2VectorSpace, s.subones}
}

// GF2Diagonal returns the diagonal of the unit hypercube.
// Same vector as returned by GF2Ones
func (s *GF2VectorSubspace) GF2Diagonal() *GF2Vector {
	return &GF2Vector{s.GF2VectorSpace, s.subones}
}

// GF2BasisVector not implemented, panic if accidently called.
// Basis vectors are only indexed for a vector space not for a subspace.
func (sp *GF2VectorSubspace) GF2BasisVector(i uint) *GF2Vector {
	panic("not implemented")
	return nil
}

// GF2VectorSpaceBasis return the set of basis vectors of s.
func (sb *GF2VectorSubspace) GF2VectorSpaceBasis() GF2VectorSet {
	set := make(GF2VectorSet, 0, sb.subdim)
	o := sb.subones
	for o != 0 {
		b := bits.TrailingZeros(o)
		v := uint(1) << b
		sp := sb.GF2VectorSpace
		vv := sp.NewGF2Vector(v)
		set = append(set, vv)
		o -= v
	}
	return set
}

// GF2VectorSpaceComplement returns the complement vector subspace
// to the given vector subspace
func (sb *GF2VectorSubspace) GF2VectorSpaceComplement() *GF2VectorSubspace {
	sp := sb.GF2VectorSpace
	spo := sp.GF2Ones()
	sbo := sb.GF2Ones()
	sbco := Not(And(spo, sbo))
	return sp.NewGF2VectorSubspace(sbco.val)
}

/////////////////////////////////////// GF2Vector /////////////////////////////

// String returns a string representing
func (v *GF2Vector) String() string {
	return fmt.Sprintf("%0[1]*[2]b", v.sp.dim, v.val)
}

// Copy return a copy of x, sharing the same vector space.
func (x *GF2Vector) Copy() *GF2Vector {
	// we allow zero value
	if x == nil {
		return x
	}
	c := GF2Vector{x.sp, x.val}
	return &c
}

// Val return the value as int.
// If no valid v is given we return 0.
func (v *GF2Vector) Val() uint {
	if v == nil {
		return 0
	}
	return v.val
}

// BitVector returns a bit vector representation
func (v *GF2Vector) BitVector() (bv *BitVector) {
	bvs := make(BitVector, v.sp.dim)
	val := v.val
	for i := range v.sp.dim {
		bvs[i] = uint8(val % 2)
		val >>= 1
	}
	return &bvs
}

// IsZeros return true if all bits are unset.
func (v *GF2Vector) IsZeros() bool {
	return v.val == 0
}

// IsOnes return true if all bits are set.
func (v *GF2Vector) IsOnes() bool {
	return v.val == v.sp.ones
}

// BasisVector return the basis vector representing the basis with index i in the same vector space.
func (v *GF2Vector) GF2BasisVector(i uint) *GF2Vector {
	return v.sp.GF2BasisVector(i)
}

// Index return the index of the coordinate of a basis vector.
// Use https://graphics.stanford.edu/~seander/bithacks.html#DetermineIfPowerOf2
// Index is zero and isBasis is false if v is no basis vector.
func (v *GF2Vector) Index() (index uint, isBasis bool) {
	c := v.val
	if (c > 0) && (c&(c-1)) == 0 {
		return uint(bits.Len(c)), true
	}
	return
}

// IsBasisVector return true if v is a basis vector.
// Use https://graphics.stanford.edu/~seander/bithacks.html#DetermineIfPowerOf2
func (v *GF2Vector) IsBasisVector() bool {
	c := v.val
	return (c > 0) && (c&(c-1)) == 0
}

// UnitVectors return the set of unit vectors of the given bit vector.
// Sometimes this is called bit decomp.
func (v *GF2Vector) UnitVectors() GF2VectorSet {
	vec := v.Val()
	res := make([]*GF2Vector, 0, bits.Len(vec))
	for vec != 0 {
		b := bits.TrailingZeros(vec)
		vb := uint(1) << b
		res = append(res, v.sp.NewGF2Vector(vb))
		vec -= vb
	}
	return res
}

/////////////////////////////////////// GF2VectorSet //////////////////////////

// Copy return a copy of set, sharing the same vector space.
func (set GF2VectorSet) Copy() GF2VectorSet {
	cpy := make(GF2VectorSet, len(set))
	for i, v := range set {
		cpy[i] = v.Copy()
	}
	return cpy
}

// Subspace return the the subspace spanned by set.
func (set GF2VectorSet) Subspace() (ssp *GF2VectorSubspace) {
	if len(set) == 0 {
		return &GF2VectorSubspace{&GF2VectorSpace{0, 0}, 0, 0}
	}
	ones := Or(set...)
	return set[0].sp.NewGF2VectorSubspace(ones.val)
}

// InSubspaceWithDim are all vectors of set contained in a subspace of dimension dim.
// Return sp and found = true if all vectors in sp, else nil and false.
func (set GF2VectorSet) InSubspaceWithDim(dim int) (sp *GF2VectorSubspace, found bool) {
	subSp := set.Subspace()
	if subSp.subdim == uint(dim) {
		return subSp, true
	}
	return
}

// HasSubspaceWithDim return first subspace of set, with dim.
// Check all combinations of subsets of a set of bit vectors
// to see wether a subset is confined to a subspace.
// If found equals false and sp is nil.
// dim is int and must be greater 0, to support combinations.
func (set GF2VectorSet) HasSubspaceWithDim(dim int) (sp *GF2VectorSubspace, found bool) {
	if dim < 0 {
		panic(fmt.Sprintf("dim = %v < 0, no Subspace defined.", dim))
	}
	if len(set) == 0 {
		// a set with no elements has no subspace
		return nil, false
	}
	if dim == 0 {
		// every set has zero space as subspace
		return &GF2VectorSubspace{set[0].sp, 0, 0}, true
	}

	// compute all combinations of subset of size dim
	subsets := Combinations(set, dim)

	for _, s := range subsets {
		st := GF2VectorSet(s)
		sp, found = st.InSubspaceWithDim(dim)
		if found {
			return
		}
	}

	return
}

// ProjectToSubspace projects the given set to a subspace.
func (set GF2VectorSet) ProjectToSubspace(sp *GF2VectorSubspace) {
	d := sp.subones
	for i := range set {
		set[i].val &= d
	}
}

// ProjectToOrthogonalComplement projects the given set orthogonal to the subspace.
func (set GF2VectorSet) ProjectToOrthogonalComplement(sp *GF2VectorSubspace) {
	d := sp.subones
	o := ^d
	for i := range set {
		set[i].val &= o
	}
}

// ContainsBitOfVector return true if any element of the set has a bit of value set
func (set GF2VectorSet) ContainsBitOfVector(v *GF2Vector) bool {
	if v.IsZeros() {
		return false
	}
	ub := v.UnitVectors()
	for _, d := range ub {
		for _, s := range set {
			cmpVal := d.val & s.val
			if cmpVal != 0 && cmpVal == d.val {
				return true
			}
		}
	}
	return false
}

// ClearBits remove the bits of v from the elements of set
func (set GF2VectorSet) ClearBits(v *GF2Vector) {
	notv := Not(v)
	for i, s := range set {
		set[i] = And(s, notv)
	}
}

/////////////////////////////////////// Functions /////////////////////////////

// Not returns ^x, the negation of x.
func Not(x *GF2Vector) *GF2Vector {
	b := GF2Vector{x.sp, x.sp.ones ^ x.val}
	return &b
}

// And return x_1 & x_2 & ...,
// panic if x_i and x_j are of vector spaces of different dimension.
func And(x ...*GF2Vector) *GF2Vector {
	n := len(x)
	if n == 0 {
		return &GF2Vector{&GF2VectorSpace{0, 0}, 0}
	}
	z := *x[0]
	for i := 1; i < n; i++ {
		y := x[i]
		if z.sp.dim != y.sp.dim {
			panic(fmt.Sprintf("And: incompatible vector spaces: "+
				"z.dim = %v != %v = y.dim",
				z.sp.dim, y.sp.dim))
		}
		z.val &= y.val
	}
	return &z
}

// Or return x_1 | x_2 | ...,
// panic, if x_i and x_j are of vector spaces of different dimension.
func Or(x ...*GF2Vector) *GF2Vector {
	n := len(x)
	if n == 0 {
		return &GF2Vector{&GF2VectorSpace{0, 0}, 0}
	}
	z := *x[0]
	for i := 1; i < n; i++ {
		y := x[i]
		if z.sp.dim != y.sp.dim {
			panic(fmt.Sprintf("Or: incompatible vector spaces: "+
				"z.dim = %v != %v = y.dim",
				z.sp.dim, y.sp.dim))
		}
		z.val |= y.val
	}
	return &z
}

// Xor return x_1 ^ x_2 ^ ...,
// panic, if x_i and x_j are of vector spaces of different dimension.
func Xor(x ...*GF2Vector) *GF2Vector {
	n := len(x)
	if n == 0 {
		return &GF2Vector{&GF2VectorSpace{0, 0}, 0}
	}
	z := *x[0]
	for i := 1; i < n; i++ {
		y := x[i]
		if z.sp.dim != y.sp.dim {
			panic(fmt.Sprintf("Xor: incompatible vector spaces: "+
				"z.dim = %v != %v = y.dim",
				z.sp.dim, y.sp.dim))
		}
		z.val ^= y.val
	}
	return &z
}

// ComplementAnd return z = Not(And(x) = ^(x_1 & x_2 & ...),
// This can be used as complement mask
func ComplementAnd(x ...*GF2Vector) *GF2Vector {
	z := And(x...)
	return Not(z)
}

// ComplementOr return z = Not(Or(x) = ^(x_1 | x_2 | ...),
// This can be used to "subtract" the Or(x) from Ones.
func ComplementOr(x ...*GF2Vector) *GF2Vector {
	z := Or(x...)
	return Not(z)
}

// ComplementXor return z = Not(Xor(x)) = ^(x_1 ^ x_2 ^ ...),
// This can be used to subtract the sum of x = Xor(x) from Ones.
func ComplementXor(x ...*GF2Vector) *GF2Vector {
	z := Xor(x...)
	return Not(z)
}

// MaskBits return z = And(x, m) = x & m.
func MaskBits(x, m *GF2Vector) *GF2Vector {
	return And(x, m)
}

// ClearBits return z = And(x, Not(m)) = x & ^m.
func ClearBits(x, m *GF2Vector) *GF2Vector {
	return And(x, Not(m))
}

// SetBits return z = Or(x, m) = x | m.
func SetBits(x, m *GF2Vector) *GF2Vector {
	return Or(x, m)
}

// ToggleBits return z = Xor(x, m) = x ^ m.
func ToggleBits(x, m *GF2Vector) *GF2Vector {
	return Xor(x, m)
}

// OnesCount returns the number of one bits ("population count") in x.
func OnesCount(x *GF2Vector) int {
	return bits.OnesCount(x.val)
}

// ScalarProduct returns the scalar product of 2 vectors, which is the norm,
// the OnesCount of the product vector.
func ScalarProduct(a, b *GF2Vector) int {
	prod := And(a, b)
	return OnesCount(prod)
}

/////////////////////////////////////// utility functions /////////////////////

// binominalCoefficient compute the binomial coefficient (n over k)
// = \prod_{j=1}^k (n+1-j)/j
func BinominalCoefficient(n, k uint) uint {
	uOne := uint(1)

	nmk := n - k
	if k > nmk {
		k = nmk
		nmk = n - k
	}

	b := uOne
	nom := n + uOne
	for j := uOne; j <= k; j++ {
		b = b * (nom - j) / j
	}
	return b
}

// Combinations return all k-element subsets from elements
func Combinations[T any](elements []T, k int) [][]T {
	// prevent reallocations of result and comb, by using final length
	est := BinominalCoefficient(uint(len(elements)), uint(k))
	combSet := make([][]T, 0, est)
	comb := make([]T, 0, k)

	// recursive closure using combSet and comb
	var recursiveCombination func(start int)
	recursiveCombination = func(start int) {
		// check for recursion end
		if len(comb) == k {
			// append copy of current comb to combSet, comb is valid only for one recursion
			temp := make([]T, len(comb))
			copy(temp, comb)
			combSet = append(combSet, temp)
			return
		}

		for i := start; i < len(elements); i++ { // iterate remaining elements
			comb = append(comb, elements[i]) // append current element
			recursiveCombination(i + 1)      // recurse with remaining elements
			comb = comb[:len(comb)-1]        // remove last element added at loop start for next run
		}
	}

	recursiveCombination(0)
	return combSet
}
