// cyk.go — Tahap 3: algoritma CYK (Cocke–Younger–Kasami).
//
// Ide dasar:
//
//	table[i][j] = himpunan variabel yang dapat menurunkan token ke-i s.d. ke-j.
//
//	1. Diagonal (panjang 1): untuk setiap token i, isi table[i][i] dengan semua
//	   variabel A yang punya aturan A -> token[i].
//	2. Panjang 2..n: substring i..j dipotong di setiap titik k (i <= k < j).
//	   Jika ada aturan A -> B C dengan B ∈ table[i][k] dan C ∈ table[k+1][j],
//	   maka A dimasukkan ke table[i][j].
//	3. Input diterima jika simbol awal (PROGRAM) ada di table[0][n-1].
//
// Kompleksitas: O(n^3 * |aturan biner|).
package main

// CYK mengembalikan true jika urutan token dapat diturunkan dari simbol awal grammar.
func CYK(tokens []Token, g *Grammar) bool {
	n := len(tokens)
	if n == 0 {
		return false // program minimal berisi 1 fungsi
	}

	// Membuat tabel n x n, setiap sel berupa himpunan (map) variabel.
	table := make([][]map[string]bool, n)
	for i := range table {
		table[i] = make([]map[string]bool, n)
		for j := range table[i] {
			table[i][j] = map[string]bool{}
		}
	}

	// Langkah 1: isi diagonal dengan aturan terminal A -> token.
	for i, tok := range tokens {
		for _, lhs := range g.TerminalRules[tok.Type] {
			table[i][i][lhs] = true
		}
	}

	// Langkah 2: isi sel untuk substring dengan panjang 2 sampai n.
	for length := 2; length <= n; length++ {
		for i := 0; i+length-1 < n; i++ {
			j := i + length - 1
			for k := i; k < j; k++ {
				left := table[i][k]
				right := table[k+1][j]
				if len(left) == 0 || len(right) == 0 {
					continue
				}
				for _, rule := range g.BinaryRules {
					if left[rule.Left] && right[rule.Right] {
						table[i][j][rule.LHS] = true
					}
				}
			}
		}
	}

	// Langkah 3: cek simbol awal di sel puncak.
	return table[0][n-1][g.Start]
}
