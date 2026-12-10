# DFA dan CYK Parser untuk Subset Bahasa C++

Compiler front-end (lexical + syntax analyzer) dalam Go untuk memvalidasi source code subset C++ bertipe tunggal `int`.

## Struktur Repository

```
.
├── main.go              program utama (CLI)
├── token.go             definisi 16 token terminal
├── splitter.go          Tahap 1: Split source code -> []string lexeme
├── dfa.go               Tahap 2: Multi-DFA (7 DFA, tanpa regex) -> []Token
├── cyk.go               Tahap 3: loader grammar_cnf.txt + algoritma CYK
├── grammar_cnf.txt      grammar dalam Chomsky Normal Form
├── main_test.go         unit test tiap tahap
├── run_tests.sh         menjalankan semua file di tests/
├── examples/example.cpp contoh input (file .cpp tidak boleh di root karena go build menolaknya)
├── docs/
│   ├── rancangan_dfa.md rancangan DFA (tabel transisi + diagram)
│   └── rancangan_cfg.md rancangan CFG + konversi manual ke CNF
└── tests/               test case acc_*.cpp (Accepted) dan rej_*.cpp (Syntax Error)
```

## Cara Menjalankan

```
go run . examples/example.cpp
go run . path/to/input.cpp path/to/grammar_cnf.txt
```

Output (tepat satu baris): `Accepted` atau `Syntax Error`.

## Pengujian

```
go test ./...
./run_tests.sh
```

## Alur Program

```
File input -> Split -> Multi-DFA --(ada lexeme ditolak)--> Syntax Error
                          |
                   semua diterima
                          v
                     CYK Parser --(PROGRAM di table[0][N-1])--> Accepted
                                 --(tidak ada)----------------> Syntax Error
```
