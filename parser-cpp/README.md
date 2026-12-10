# DFA dan CYK Parser untuk Subset Bahasa C++

Tugas Proyek Teori Bahasa dan Automata. Program ini adalah *compiler front-end* (lexical dan syntax analyzer) dalam Go yang memvalidasi source code subset C++ bertipe tunggal `int`.

## Cara menjalankan

Butuh Go 1.21 atau lebih baru.



```bash
cd .\parser-cpp\
go run . path/to/input.cpp
go run . path/to/input.cpp path/to/grammar_cnf.txt   # grammar opsional
```

Jika argumen kedua tidak diberikan, program memakai `grammar_cnf.txt` di folder saat ini. Output ke stdout selalu tepat satu baris: `Accepted` atau `Syntax Error`.

Untuk melihat hasil setiap tahap (lexeme, token, hasil CYK), jalankan dengan `DEBUG=1`. Output debug ditulis ke stderr sehingga stdout tetap satu baris:

```bash
DEBUG=1 go run . testcases/acc_1.cpp
```

## Alur program

```
File .cpp → Split → Multi-DFA → CYK Parser → Accepted / Syntax Error
```

1. **Split** (`splitter.go`): memecah teks menjadi lexeme. Whitespace dibuang. `( ) { } , ; + - * /` dipotong berdiri sendiri. `== != <= >=` dipertahankan utuh, begitu juga `= < > !` tunggal. Rangkaian karakter lain yang menempel (misalnya `2total`) dibiarkan utuh.
2. **Multi-DFA** (`dfa.go`): setiap lexeme diuji ke 7 DFA berurutan sesuai prioritas. Setiap DFA memakai tabel transisi yang dibuat manual, tanpa `regexp`. Jika ada lexeme yang ditolak semua DFA, hasilnya `Syntax Error`.
3. **CYK Parser** (`grammar.go`, `cyk.go`): membaca grammar CNF dari `grammar_cnf.txt`, lalu menjalankan algoritma CYK. Input diterima jika `PROGRAM` ada di sel puncak tabel.

## Struktur repository

| File | Isi |
|---|---|
| `main.go` | Membaca argumen CLI dan menjalankan ketiga tahap |
| `splitter.go` | Tahap 1, fungsi `Split` |
| `dfa.go` | Tahap 2, 7 DFA (`dfaKeyword` … `dfaDelimiter`) dan `Tokenize` |
| `grammar.go` | Membaca dan memvalidasi `grammar_cnf.txt` |
| `cyk.go` | Tahap 3, algoritma CYK |
| `grammar_cnf.txt` | Grammar dalam Chomsky Normal Form |
| `docs/rancangan_dfa.md` | Diagram state dan tabel transisi setiap DFA |
| `docs/rancangan_cfg_cnf.md` | CFG awal dan langkah konversi manual ke CNF |
| `testcases/` | Test case dari soal |

## Hasil uji

| File | Hasil | Keterangan |
|---|---|---|
| `testcases/acc_1.cpp` | Accepted | |
| `testcases/rej_dfa.cpp` | Syntax Error | `2total` ditolak semua DFA |
| `testcases/rej_cfg.cpp` | Syntax Error | `;` hilang dan kondisi `if` tanpa kurung |

Cara menguji semua test case sekaligus:

```bash
for f in testcases/*.cpp; do echo "$f: $(go run . $f)"; done
```
