# Rancangan CFG dan Konversi ke CNF

## 1. Terminal

16 token dari Multi-DFA:

`KW_INT KW_IF KW_ELSE KW_WHILE KW_RETURN ID INT_LIT ASSIGN REL_OP ARITH_OP LPAREN RPAREN LBRACE RBRACE COMMA SEMI`

## 2. CFG Asli

Start symbol: **PROGRAM**

```
PROGRAM  -> FUNC | FUNC PROGRAM
FUNC     -> KW_INT ID LPAREN RPAREN BLOCK
          | KW_INT ID LPAREN PARAMS RPAREN BLOCK
PARAMS   -> PARAM | PARAM COMMA PARAMS
PARAM    -> KW_INT ID
BLOCK    -> LBRACE STMTS RBRACE
STMTS    -> STMT | STMT STMTS
STMT     -> KW_INT ID ASSIGN EXPR SEMI
          | ID ASSIGN EXPR SEMI
          | KW_RETURN EXPR SEMI
          | KW_IF LPAREN COND RPAREN BLOCK
          | KW_IF LPAREN COND RPAREN BLOCK KW_ELSE BLOCK
          | KW_WHILE LPAREN COND RPAREN BLOCK
COND     -> EXPR REL_OP EXPR | EXPR
EXPR     -> EXPR ARITH_OP TERM | TERM
TERM     -> ID | INT_LIT | LPAREN EXPR RPAREN
```

Keterkaitan dengan aturan bahasa:

| Aturan soal | Produksi |
|---|---|
| Program = 1 atau lebih fungsi `int` | `PROGRAM -> FUNC \| FUNC PROGRAM` |
| Fungsi dengan/tanpa parameter | dua alternatif `FUNC` |
| Blok `{ }` minimal 1 statement | `BLOCK -> LBRACE STMTS RBRACE`, `STMTS` tidak punya ε |
| `int x = expr;`, `x = expr;`, `return expr;` | tiga alternatif pertama `STMT` |
| `if`, `if-else`, `while` wajib pakai `( )` dan blok | tiga alternatif terakhir `STMT` |
| Kondisi = perbandingan atau expr tunggal | `COND` |
| Operator biner, sub-ekspresi, ID, integer | `EXPR`, `TERM` |

Karena DFA tidak membedakan `+ -` dengan `* /` (semuanya ARITH_OP), grammar ekspresi cukup satu tingkat (`EXPR ARITH_OP TERM`); tugas parser hanya memvalidasi struktur, bukan menghitung nilai. Rekursi kiri tidak masalah untuk CYK.

## 3. Konversi ke CNF (manual)

CNF hanya mengizinkan `A -> B C` atau `A -> a`.

### Langkah 1 — Hapus produksi ε
Tidak ada produksi ε di CFG ini, langkah dilewati.

### Langkah 2 — Ganti terminal di ruas kanan yang panjangnya ≥ 2 dengan variabel baru

| Variabel baru | Terminal |
|---|---|
| T_INT | KW_INT |
| T_IF | KW_IF |
| T_ELSE | KW_ELSE |
| T_WHILE | KW_WHILE |
| T_RET | KW_RETURN |
| T_ID | ID |
| T_ASSIGN | ASSIGN |
| T_REL | REL_OP |
| T_OP | ARITH_OP |
| T_LP | LPAREN |
| T_RP | RPAREN |
| T_LB | LBRACE |
| T_RB | RBRACE |
| T_COMMA | COMMA |
| T_SEMI | SEMI |

`INT_LIT` dan `ID` yang berdiri sendiri (`TERM -> ID`, `TERM -> INT_LIT`) sudah berbentuk CNF sehingga dibiarkan.

### Langkah 3 — Pecah ruas kanan yang panjangnya > 2 menjadi rantai biner

| Produksi asal | Hasil |
|---|---|
| FUNC → T_INT T_ID T_LP T_RP BLOCK | FUNC → T_INT F1, F1 → T_ID F2, F2 → T_LP F3, F3 → T_RP BLOCK |
| FUNC → T_INT T_ID T_LP PARAMS T_RP BLOCK | memakai F1, F2 yang sama, F3 → PARAMS F4, F4 → T_RP BLOCK |
| PARAMS → PARAM T_COMMA PARAMS | PARAMS → PARAM P1, P1 → T_COMMA PARAMS |
| BLOCK → T_LB STMTS T_RB | BLOCK → T_LB B1, B1 → STMTS T_RB |
| STMT → T_INT T_ID T_ASSIGN EXPR T_SEMI | STMT → T_INT D1, D1 → T_ID D2, D2 → T_ASSIGN D3, D3 → EXPR T_SEMI |
| STMT → T_ID T_ASSIGN EXPR T_SEMI | STMT → T_ID D2 (memakai ulang D2) |
| STMT → T_RET EXPR T_SEMI | STMT → T_RET D3 (memakai ulang D3) |
| STMT → T_IF T_LP COND T_RP BLOCK | STMT → T_IF I1, I1 → T_LP I2, I2 → COND I3, I3 → T_RP BLOCK |
| STMT → T_WHILE T_LP COND T_RP BLOCK | STMT → T_WHILE I1 (ekor sama dengan if) |
| STMT → T_IF T_LP COND T_RP BLOCK T_ELSE BLOCK | STMT → T_IF IE1, IE1 → T_LP IE2, IE2 → COND IE3, IE3 → T_RP IE4, IE4 → BLOCK ELSEPART, ELSEPART → T_ELSE BLOCK |
| COND → EXPR T_REL EXPR | COND → EXPR C1, C1 → T_REL EXPR |
| EXPR → EXPR T_OP TERM | EXPR → EXPR E1, E1 → T_OP TERM |
| TERM → T_LP EXPR T_RP | TERM → T_LP E2, E2 → EXPR T_RP |

### Langkah 4 — Hapus unit production

| Unit production | Diganti dengan semua alternatif ruas kanannya |
|---|---|
| PROGRAM → FUNC | PROGRAM → T_INT F1 |
| PARAMS → PARAM | PARAMS → T_INT T_ID |
| STMTS → STMT | STMTS → T_INT D1 \| T_ID D2 \| T_RET D3 \| T_IF I1 \| T_IF IE1 \| T_WHILE I1 |
| EXPR → TERM | EXPR → T_LP E2 \| ID \| INT_LIT |
| COND → EXPR | COND → EXPR E1 \| T_LP E2 \| ID \| INT_LIT |

## 4. Hasil CNF

Isi lengkapnya ada di [`grammar_cnf.txt`](../grammar_cnf.txt):

```
PROGRAM -> FUNC PROGRAM | T_INT F1
FUNC    -> T_INT F1
F1 -> T_ID F2        F2 -> T_LP F3
F3 -> PARAMS F4 | T_RP BLOCK
F4 -> T_RP BLOCK
PARAMS -> PARAM P1 | T_INT T_ID
P1 -> T_COMMA PARAMS
PARAM -> T_INT T_ID
BLOCK -> T_LB B1     B1 -> STMTS T_RB
STMTS -> STMT STMTS | T_INT D1 | T_ID D2 | T_RET D3 | T_IF I1 | T_IF IE1 | T_WHILE I1
STMT  -> T_INT D1 | T_ID D2 | T_RET D3 | T_IF I1 | T_IF IE1 | T_WHILE I1
D1 -> T_ID D2        D2 -> T_ASSIGN D3     D3 -> EXPR T_SEMI
I1 -> T_LP I2        I2 -> COND I3         I3 -> T_RP BLOCK
IE1 -> T_LP IE2      IE2 -> COND IE3       IE3 -> T_RP IE4
IE4 -> BLOCK ELSEPART                      ELSEPART -> T_ELSE BLOCK
COND -> EXPR C1 | EXPR E1 | T_LP E2 | ID | INT_LIT
C1 -> T_REL EXPR
EXPR -> EXPR E1 | T_LP E2 | ID | INT_LIT
E1 -> T_OP TERM      E2 -> EXPR T_RP
TERM -> T_LP E2 | ID | INT_LIT
T_INT -> KW_INT  ...  T_SEMI -> SEMI   (15 aturan terminal)
```

## 5. Algoritma CYK

Untuk N token, dibuat tabel segitiga `table[i][j]` = himpunan variabel yang dapat menurunkan token ke-i sampai ke-j.

1. **Diagonal (panjang 1):** `table[i][i]` = semua A dengan aturan `A -> token[i]`.
2. **Panjang 2 … N:** untuk setiap titik potong k di antara i dan j, jika `B ∈ table[i][k]` dan `C ∈ table[k+1][j]` serta ada aturan `A -> B C`, maka `A` dimasukkan ke `table[i][j]`.
3. **Keputusan:** jika `PROGRAM ∈ table[0][N-1]` → `Accepted`, selain itu → `Syntax Error`.

Kompleksitas: O(N³ · |R|), dengan |R| = jumlah aturan biner.

### Contoh penelusuran singkat

Token `return x ;` → `KW_RETURN ID SEMI`

| | j=0 | j=1 | j=2 |
|---|---|---|---|
| i=0 | T_RET | – | STMT, STMTS |
| i=1 | | T_ID, EXPR, COND, TERM | D3 |
| i=2 | | | T_SEMI |

`table[1][2]` berisi D3 (karena `D3 -> EXPR T_SEMI`), lalu `table[0][2]` berisi STMT dan STMTS (karena `STMT -> T_RET D3`).
