# Rancangan CFG dan Konversi ke CNF (Syntax Analyzer)

Dokumen ini menjelaskan grammar yang dipakai CYK parser: mulai dari CFG yang dirancang berdasarkan tabel aturan bahasa, lalu langkah-langkah konversi manual ke Chomsky Normal Form (CNF). Hasil akhirnya tersimpan di `grammar_cnf.txt`.

Terminal grammar adalah 16 token hasil Multi-DFA:
`KW_INT KW_IF KW_ELSE KW_WHILE KW_RETURN ID INT_LIT ASSIGN REL_OP ARITH_OP LPAREN RPAREN LBRACE RBRACE COMMA SEMI`

Simbol awal: `PROGRAM`.

---

## 1. CFG awal

Dirancang langsung dari Tabel Aturan Bahasa Target:

```
PROGRAM     → FUNC | FUNC PROGRAM
FUNC        → KW_INT ID LPAREN PARAMS RPAREN BLOCK
            | KW_INT ID LPAREN RPAREN BLOCK
PARAMS      → PARAM | PARAM COMMA PARAMS
PARAM       → KW_INT ID
BLOCK       → LBRACE STMTS RBRACE
STMTS       → STMT | STMT STMTS
STMT        → DECL_STMT | ASSIGN_STMT | RETURN_STMT | IF_STMT | WHILE_STMT
DECL_STMT   → KW_INT ID ASSIGN EXPR SEMI
ASSIGN_STMT → ID ASSIGN EXPR SEMI
RETURN_STMT → KW_RETURN EXPR SEMI
IF_STMT     → KW_IF LPAREN COND RPAREN BLOCK
            | KW_IF LPAREN COND RPAREN BLOCK KW_ELSE BLOCK
WHILE_STMT  → KW_WHILE LPAREN COND RPAREN BLOCK
COND        → EXPR REL_OP EXPR | EXPR
EXPR        → EXPR ARITH_OP FACTOR | FACTOR
FACTOR      → LPAREN EXPR RPAREN | ID | INT_LIT
```

Keterkaitan dengan aturan bahasa:

| Aturan bahasa | Cara grammar memenuhinya |
|---|---|
| Program berisi 1 atau lebih fungsi `int` | `PROGRAM → FUNC \| FUNC PROGRAM` |
| Fungsi boleh tanpa parameter | Alternatif kedua `FUNC` tanpa `PARAMS`, sehingga tidak perlu produksi ε |
| Parameter dipisah koma | `PARAMS → PARAM COMMA PARAMS` (koma di akhir seperti `int a,` ditolak) |
| Blok wajib dan minimal 1 statement | `BLOCK → LBRACE STMTS RBRACE`, dengan `STMTS` minimal satu `STMT` |
| Hanya 3 jenis statement sederhana + if/else/while | `STMT` hanya punya 5 alternatif; tidak ada blok berdiri sendiri, `else if`, atau `int x;` |
| Kondisi wajib dalam kurung, berupa perbandingan atau expr tunggal | `IF_STMT`/`WHILE_STMT` memakai `LPAREN COND RPAREN`, `COND → EXPR REL_OP EXPR \| EXPR` |
| Ekspresi: operator biner, sub-ekspresi dalam kurung, identifier, integer | `EXPR`, `FACTOR` |

Catatan tentang `EXPR`: semua operator aritmetika menjadi satu token `ARITH_OP`, sehingga grammar tidak perlu membedakan prioritas `*` dan `+`. Bentuk rekursi kiri `EXPR → EXPR ARITH_OP FACTOR` dipilih agar grammar tidak ambigu. Rekursi kiri tidak menjadi masalah bagi CYK, berbeda dengan parser top-down.

---

## 2. Konversi ke CNF

CNF hanya mengizinkan dua bentuk aturan: `A → B C` (dua variabel) atau `A → a` (satu terminal).

### Langkah 1: Menghapus produksi ε

CFG di atas sengaja dirancang tanpa produksi ε (kasus fungsi tanpa parameter ditangani alternatif tersendiri). Langkah ini tidak mengubah apa pun.

### Langkah 2: Menghapus unit production (A → B)

Unit production yang ada:

| Unit production | Penggantinya |
|---|---|
| `PROGRAM → FUNC` | `PROGRAM` mewarisi semua aturan `FUNC` |
| `PARAMS → PARAM` | `PARAMS → KW_INT ID` |
| `STMT → DECL_STMT` (dan 4 lainnya) | `STMT` mewarisi aturan kelima jenis statement |
| `STMTS → STMT` | `STMTS` mewarisi semua aturan `STMT` (hasil baris di atas) |
| `COND → EXPR` | `COND` mewarisi semua aturan `EXPR` |
| `EXPR → FACTOR` | `EXPR` mewarisi semua aturan `FACTOR` |

Urutan penggantian: `EXPR → FACTOR` dulu, baru `COND → EXPR`, supaya `COND` ikut mendapat aturan `FACTOR`. Hal yang sama berlaku untuk `STMT` sebelum `STMTS`.

Hasil setelah langkah 2:

```
PROGRAM → FUNC PROGRAM
        | KW_INT ID LPAREN PARAMS RPAREN BLOCK
        | KW_INT ID LPAREN RPAREN BLOCK
FUNC    → KW_INT ID LPAREN PARAMS RPAREN BLOCK
        | KW_INT ID LPAREN RPAREN BLOCK
PARAMS  → KW_INT ID | PARAM COMMA PARAMS
PARAM   → KW_INT ID
BLOCK   → LBRACE STMTS RBRACE
STMTS   → STMT STMTS | (semua alternatif STMT di bawah)
STMT    → KW_INT ID ASSIGN EXPR SEMI
        | ID ASSIGN EXPR SEMI
        | KW_RETURN EXPR SEMI
        | KW_IF LPAREN COND RPAREN BLOCK
        | KW_IF LPAREN COND RPAREN BLOCK KW_ELSE BLOCK
        | KW_WHILE LPAREN COND RPAREN BLOCK
COND    → EXPR REL_OP EXPR | EXPR ARITH_OP FACTOR | LPAREN EXPR RPAREN | ID | INT_LIT
EXPR    → EXPR ARITH_OP FACTOR | LPAREN EXPR RPAREN | ID | INT_LIT
FACTOR  → LPAREN EXPR RPAREN | ID | INT_LIT
```

Variabel `DECL_STMT`, `ASSIGN_STMT`, `RETURN_STMT`, `IF_STMT`, `WHILE_STMT` tidak lagi dipakai, jadi dihapus.

### Langkah 3: Mengganti terminal di aturan panjang

Setiap terminal yang muncul di aturan dengan ruas kanan lebih dari satu simbol diganti dengan variabel pembungkus baru:

```
T_INT → KW_INT      T_IF → KW_IF        T_ELSE → KW_ELSE
T_WHILE → KW_WHILE  T_RETURN → KW_RETURN
T_ID → ID           T_ASSIGN → ASSIGN   T_RELOP → REL_OP
T_ARITH → ARITH_OP  T_LP → LPAREN       T_RP → RPAREN
T_LB → LBRACE       T_RB → RBRACE       T_COMMA → COMMA
T_SEMI → SEMI
```

`INT_LIT` tidak perlu pembungkus karena hanya muncul sendirian (`EXPR → INT_LIT`, dst.), dan aturan seperti itu sudah CNF.

Contoh: `STMT → KW_RETURN EXPR SEMI` menjadi `STMT → T_RETURN EXPR T_SEMI`.

### Langkah 4: Memecah aturan dengan lebih dari 2 variabel

Aturan panjang dipecah dari kiri menjadi rantai aturan biner. Bagian akhir yang sama dipakai bersama supaya grammar lebih ringkas.

**Fungsi** `T_INT T_ID T_LP PARAMS T_RP BLOCK` dan `T_INT T_ID T_LP T_RP BLOCK`:
```
FUNC      → T_INT FUNC_NAME
FUNC_NAME → T_ID FUNC_SIG          (ID ( ...)
FUNC_SIG  → T_LP FUNC_REST         (( ...)
FUNC_REST → PARAMS RP_BLOCK        (params ) block)
FUNC_REST → T_RP BLOCK             () block, tanpa parameter)
RP_BLOCK  → T_RP BLOCK             () block)
```
Aturan `PROGRAM` yang diwarisi dari `FUNC` menjadi `PROGRAM → T_INT FUNC_NAME`.

**Parameter** `PARAM T_COMMA PARAMS`:
```
PARAMS       → PARAM COMMA_PARAMS
COMMA_PARAMS → T_COMMA PARAMS
```

**Blok** `T_LB STMTS T_RB`:
```
BLOCK      → T_LB BLOCK_REST
BLOCK_REST → STMTS T_RB
```

**Deklarasi, assignment, return** (berbagi akhiran `EXPR T_SEMI`):
```
STMT        → T_INT ASSIGN_TAIL        int ID = expr ;
ASSIGN_TAIL → T_ID ASSIGN_REST
STMT        → T_ID ASSIGN_REST         ID = expr ;
ASSIGN_REST → T_ASSIGN EXPR_SEMI
STMT        → T_RETURN EXPR_SEMI       return expr ;
EXPR_SEMI   → EXPR T_SEMI
```

**If, if-else, while** (berbagi `( cond ) block`):
```
STMT            → T_IF COND_BLOCK          if ( cond ) block
STMT            → T_IF IF_ELSE_REST        if ( cond ) block else block
STMT            → T_WHILE COND_BLOCK       while ( cond ) block
COND_BLOCK      → T_LP COND_BLOCK_REST
COND_BLOCK_REST → COND RP_BLOCK
IF_ELSE_REST    → COND_BLOCK ELSE_PART
ELSE_PART       → T_ELSE BLOCK
```

**Kondisi dan ekspresi**:
```
COND         → EXPR RELOP_EXPR
RELOP_EXPR   → T_RELOP EXPR
COND         → EXPR ARITH_FACTOR
EXPR         → EXPR ARITH_FACTOR
ARITH_FACTOR → T_ARITH FACTOR
COND | EXPR | FACTOR → T_LP EXPR_RP
EXPR_RP      → EXPR T_RP
```

`STMTS` mendapat salinan keenam aturan `STMT` di atas, ditambah `STMTS → STMT STMTS`.

---

## 3. Grammar CNF akhir

Isi ini sama persis dengan `grammar_cnf.txt` (64 aturan: 43 biner, 21 terminal).

```
PROGRAM -> FUNC PROGRAM
PROGRAM -> T_INT FUNC_NAME
FUNC -> T_INT FUNC_NAME
FUNC_NAME -> T_ID FUNC_SIG
FUNC_SIG -> T_LP FUNC_REST
FUNC_REST -> PARAMS RP_BLOCK
FUNC_REST -> T_RP BLOCK
PARAMS -> PARAM COMMA_PARAMS
PARAMS -> T_INT T_ID
COMMA_PARAMS -> T_COMMA PARAMS
PARAM -> T_INT T_ID
BLOCK -> T_LB BLOCK_REST
BLOCK_REST -> STMTS T_RB
RP_BLOCK -> T_RP BLOCK
STMTS -> STMT STMTS
STMTS -> T_INT ASSIGN_TAIL
STMTS -> T_ID ASSIGN_REST
STMTS -> T_RETURN EXPR_SEMI
STMTS -> T_IF COND_BLOCK
STMTS -> T_IF IF_ELSE_REST
STMTS -> T_WHILE COND_BLOCK
STMT -> T_INT ASSIGN_TAIL
STMT -> T_ID ASSIGN_REST
STMT -> T_RETURN EXPR_SEMI
STMT -> T_IF COND_BLOCK
STMT -> T_IF IF_ELSE_REST
STMT -> T_WHILE COND_BLOCK
ASSIGN_TAIL -> T_ID ASSIGN_REST
ASSIGN_REST -> T_ASSIGN EXPR_SEMI
EXPR_SEMI -> EXPR T_SEMI
COND_BLOCK -> T_LP COND_BLOCK_REST
COND_BLOCK_REST -> COND RP_BLOCK
IF_ELSE_REST -> COND_BLOCK ELSE_PART
ELSE_PART -> T_ELSE BLOCK
COND -> EXPR RELOP_EXPR
RELOP_EXPR -> T_RELOP EXPR
COND -> EXPR ARITH_FACTOR
COND -> T_LP EXPR_RP
COND -> ID
COND -> INT_LIT
EXPR -> EXPR ARITH_FACTOR
EXPR -> T_LP EXPR_RP
EXPR -> ID
EXPR -> INT_LIT
ARITH_FACTOR -> T_ARITH FACTOR
FACTOR -> T_LP EXPR_RP
FACTOR -> ID
FACTOR -> INT_LIT
EXPR_RP -> EXPR T_RP
T_INT -> KW_INT
T_IF -> KW_IF
T_ELSE -> KW_ELSE
T_WHILE -> KW_WHILE
T_RETURN -> KW_RETURN
T_ID -> ID
T_ASSIGN -> ASSIGN
T_RELOP -> REL_OP
T_ARITH -> ARITH_OP
T_LP -> LPAREN
T_RP -> RPAREN
T_LB -> LBRACE
T_RB -> RBRACE
T_COMMA -> COMMA
T_SEMI -> SEMI
```

---

## 4. Contoh kecil cara kerja CYK

Token `ID ARITH_OP INT_LIT` (misalnya `x + 1`):

| Panjang | Sel | Isi | Alasan |
|---|---|---|---|
| 1 | [0,0] `ID` | T_ID, EXPR, FACTOR, COND | aturan `X → ID` |
| 1 | [1,1] `ARITH_OP` | T_ARITH | `T_ARITH → ARITH_OP` |
| 1 | [2,2] `INT_LIT` | EXPR, FACTOR, COND | aturan `X → INT_LIT` |
| 2 | [0,1] | ∅ | tidak ada aturan `X → (…) T_ARITH` |
| 2 | [1,2] | ARITH_FACTOR | `ARITH_FACTOR → T_ARITH FACTOR` |
| 3 | [0,2] | EXPR, COND | potong k=0: `EXPR → EXPR ARITH_FACTOR`, `COND → EXPR ARITH_FACTOR` |

Untuk program utuh, prosesnya sama. Input diterima jika `PROGRAM` ada di sel [0, n−1].

---

## 5. Contoh yang ditolak grammar

| Input | Alasan ditolak |
|---|---|
| `int x = 5` tanpa `;` | `ASSIGN_REST` membutuhkan `EXPR_SEMI` |
| `if x == 5 { … }` | `COND_BLOCK` wajib diawali `T_LP` |
| `int f() { }` | `BLOCK_REST → STMTS T_RB`, dan `STMTS` minimal 1 statement |
| `else if (…)` | `ELSE_PART → T_ELSE BLOCK`, setelah `else` wajib `{` |
| `int x;` | deklarasi wajib memakai `= expr` |
| `{ return 1; }` di dalam blok | tidak ada `STMT` yang diawali `T_LB` |
| `return g(1);` | `EXPR` tidak mengenal pemanggilan fungsi |
| `if (a < b < c)` | `COND` hanya boleh satu `REL_OP` |
