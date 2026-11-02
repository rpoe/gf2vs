package main

import (
	"fmt"
)

// Berechnet die Basis des Kerns für eine Matrix in reduzierter Zeilenstufenform.
// Es wird angenommen, dass die führenden Elemente (Pivots) alle den Wert 1 haben.
func berechneKern(rref [][]float64) [][]float64 {
	if len(rref) == 0 {
		return nil
	}
	rows := len(rref)
	cols := len(rref[0])

	// 1. Spalten analysieren: Welche sind Pivot-Spalten (gebunden)?
	isPivot := make([]bool, cols)
	pivotToRow := make(map[int]int) // Ordnet der Pivot-Spalte die zugehörige Zeile zu

	currentRow := 0
	for c := 0; c < cols; c++ {
		if currentRow < rows && rref[currentRow][c] == 1.0 {
			// Prüfen, ob es wirklich das erste Nicht-Null-Element (Pivot) in dieser Zeile ist
			isFirst := true
			for i := 0; i < c; i++ {
				if rref[currentRow][i] != 0 {
					isFirst = false
					break
				}
			}
			if isFirst {
				isPivot[c] = true
				pivotToRow[c] = currentRow
				currentRow++
			}
		}
	}

	// 2. Freie Spalten (Variablen) identifizieren
	var freeCols []int
	for c := 0; c < cols; c++ {
		if !isPivot[c] {
			freeCols = append(freeCols, c)
		}
	}

	// Wenn es keine freien Variablen gibt, ist der Kern trivial (enthält nur die 0)
	if len(freeCols) == 0 {
		return [][]float64{make([]float64, cols)}
	}

	// 3. Basisvektoren konstruieren
	// Jede freie Variable erzeugt genau einen Basisvektor im Kern.
	var basis [][]float64

	for _, freeCol := range freeCols {
		// Erstelle einen neuen Vektor für die aktuelle freie Variable
		vektor := make([]float64, cols)

		// Setze die freie Variable selbst auf 1 (Standardbasis-Ansatz für Parameter)
		vektor[freeCol] = 1.0

		// Bestimme die Werte für die gebundenen (Pivot) Variablen
		for c := 0; c < cols; c++ {
			if isPivot[c] {
				r := pivotToRow[c]
				// Da x_pivot + rref[r][freeCol]*x_free = 0 gilt,
				// ist x_pivot = -rref[r][freeCol] * x_free.
				// Da x_free = 1.0 ist, entspricht das einfach dem negierten Wert aus der Matrix.
				vektor[c] = -rref[r][freeCol]
			}
		}
		basis = append(basis, vektor)
	}

	return basis
}

func main() {
	// Beispiel-Matrix in reduzierter Zeilenstufenform (RREF)
	// Entspricht dem System:
	// x1 + 2*x2 + 0*x3 = 0  (Zeile 0, Pivot in Spalte 0)
	// 0  + 0  + 1*x3 = 0  (Zeile 1, Pivot in Spalte 2)
	// Spalte 1 (x2) hat kein führendes Element -> Frei!
	matrix := [][]float64{
		{1.0, 2.0, 0.0},
		{0.0, 0.0, 1.0},
	}

	fmt.Println("Eingabematrix (RREF):")
	for _, row := range matrix {
		fmt.Println(row)
	}

	basis := berechneKern(matrix)

	fmt.Println("\nBasis des Kerns:")
	for i, v := range basis {
		fmt.Printf("Vektor %d: %v\n", i+1, v)
	}

	// Beispiel von Maths from Nothing
	matrix = [][]float64{
		{1, 0, -1./3., 4./3.},
		{0, 1, -4./3., -5./3.},
	}

	fmt.Println("Eingabematrix (RREF):")
	for _, row := range matrix {
		fmt.Println(row)
	}

	basis = berechneKern(matrix)

	fmt.Println("\nBasis des Kerns:")
	for i, v := range basis {
		fmt.Printf("Vektor %d: %v\n", i+1, v)
	}

}
