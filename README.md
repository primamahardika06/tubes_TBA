# DFA untuk Potongan Kode Bahasa C++

Tugas Proyek Teori Bahasa dan Automata. Program Go ini memvalidasi penulisan potongan kode subset C++ menggunakan Multi-DFA, lalu mencetak daftar token-nya.

## Cara menjalankan

Butuh Go 1.21 atau lebih baru. Jalankan dari folder yang berisi `main.go`.

```bash
go run .                          # memproses testcases/example.cpp
go run . testcases/acc.cpp  
go run . testcases/rej.cpp        # memproses file tertentu
```

Output ke stdout:
- Daftar token, misalnya `[VAR, ASSIGN, INT_LIT, SEMI]`, jika semua string diterima DFA.
- `Syntax Error`, jika ada string yang ditolak oleh semua DFA.

Contoh:

```
> go run . testcases/acc.cpp
[VAR, ASSIGN, LPAREN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, RPAREN, SEMI]

> go run . testcases/rej.cpp
Syntax Error
```

### Mode debug

Menampilkan hasil Split dan DFA yang menerima atau menolak setiap string. Output debug ditulis ke stderr, sehingga output utama tetap satu baris.

Windows (PowerShell):
```powershell
$env:DEBUG="1"; go run . testcases/example.cpp
$env:DEBUG=""     # untuk mematikan
```

Linux / Mac / Git Bash:
```bash
DEBUG=1 go run . testcases/example.cpp
```

### Menjalankan semua test case

Windows (PowerShell):
```powershell
Get-ChildItem testcases\*.cpp | ForEach-Object { "$($_.Name): $(go run . $_.FullName)" }
```

Linux / Mac / Git Bash:
```bash
for f in testcases/*.cpp; do echo "$f: $(go run . $f)"; done
```

## Alur program

```
File .cpp → 1. Split → []string → 2. Multi-DFA → []Token  atau  "Syntax Error"
```

1. **Split** (`splitter.go`): memecah teks menjadi string. Whitespace dibuang. `( ) ; = + - * /` dipotong berdiri sendiri walaupun menempel. Karakter lain yang menempel (misalnya `2total`, `3.14`) dibiarkan utuh agar diuji DFA.
2. **Multi-DFA** (`dfa.go`): setiap string diuji ke 5 DFA berurutan. Setiap DFA memakai tabel transisi yang dibuat manual, tanpa `regexp`.

| Prioritas | Fungsi | Pola | Token |
|---|---|---|---|
| 1 | `dfaVariable` | huruf/`_` diikuti huruf/digit/`_` | VAR |
| 2 | `dfaInteger` | satu atau lebih digit | INT_LIT |
| 3 | `dfaAssignOp` | `=` | ASSIGN |
| 4 | `dfaArithOp` | `+ - * /` | ARITH_OP |
| 5 | `dfaDelimiter` | `( ) ;` | LPAREN, RPAREN, SEMI |

## Struktur repository

| File | Isi |
|---|---|
| `main.go` | Kode utama: membaca file `.cpp` dan menjalankan kedua tahap |
| `splitter.go` | Tahap 1, fungsi `Split` |
| `dfa.go` | Tahap 2, kelima DFA dan fungsi `MultiDFA` |
| `testcases/example.cpp` | Contoh input dari spesifikasi tugas |
| `testcases/acc.cpp`, `testcases/rej.cpp` | Test case dari spesifikasi tugas |
| `docs/rancangan_dfa.md` | Definisi formal, diagram, dan tabel transisi tiap DFA |
| `docs/rancangan_dfa.pdf` | STD manual tiap DFA |
| `docs/hasil_run.pdf` | Contoh hasil run program |

File `.cpp` sengaja diletakkan di folder `testcases/`, bukan sejajar dengan `main.go`. Go menolak mem-build package yang foldernya berisi file `.cpp`.

## Hasil uji

| File | Output |
|---|---|
| `testcases/example.cpp` | `[VAR, ASSIGN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, SEMI]` |
| `testcases/acc.cpp` | `[VAR, ASSIGN, LPAREN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, RPAREN, SEMI]` |
| `testcases/rej.cpp` | `Syntax Error` (`2total` ditolak semua DFA) |
