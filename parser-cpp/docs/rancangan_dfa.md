# Rancangan DFA (Lexical Analyzer)

Setiap lexeme hasil Split diuji ke 7 DFA berikut **secara berurutan**. DFA pertama yang berakhir di state akhir (Accept) menentukan tokennya. Jika semua DFA menolak, program mencetak `Syntax Error`.

Semua DFA diimplementasikan di `dfa.go` sebagai **state transition table** (`map[state]map[karakter]state`), tanpa package `regexp`. Karakter yang tidak punya transisi dari state saat ini membawa DFA ke *dead state* (∅), yaitu Reject. Dead state tidak digambar di diagram agar tetap ringkas.

Notasi diagram: lingkaran ganda adalah state akhir (Accept).

| Prioritas | Fungsi | Token |
|---|---|---|
| 1 | `dfaKeyword` | KW_INT, KW_IF, KW_ELSE, KW_WHILE, KW_RETURN |
| 2 | `dfaIdentifier` | ID |
| 3 | `dfaInteger` | INT_LIT |
| 4 | `dfaAssignOp` | ASSIGN |
| 5 | `dfaRelOp` | REL_OP |
| 6 | `dfaArithOp` | ARITH_OP |
| 7 | `dfaDelimiter` | LPAREN, RPAREN, LBRACE, RBRACE, COMMA, SEMI |

Mengapa urutan penting: `int` diterima oleh `dfaKeyword` dan `dfaIdentifier` sekaligus. Karena keyword dicek lebih dulu, `int` menjadi `KW_INT`, bukan `ID`. Begitu juga `=` diterima `dfaAssignOp` (prioritas 4), sedangkan `==` ditolak `dfaAssignOp` lalu diterima `dfaRelOp`.

---

## 1. dfaKeyword

M = (Q, Σ, δ, q0, F), dengan Q = {q0, …, q19}, Σ = huruf, F = {q3, q4, q8, q13, q19}.

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|i| q1
    q1 -->|n| q2
    q2 -->|t| q3(((q3 int)))
    q1 -->|f| q4(((q4 if)))
    q0 -->|e| q5
    q5 -->|l| q6
    q6 -->|s| q7
    q7 -->|e| q8(((q8 else)))
    q0 -->|w| q9
    q9 -->|h| q10
    q10 -->|i| q11
    q11 -->|l| q12
    q12 -->|e| q13(((q13 while)))
    q0 -->|r| q14
    q14 -->|e| q15
    q15 -->|t| q16
    q16 -->|u| q17
    q17 -->|r| q18
    q18 -->|n| q19(((q19 return)))
```

| State | i | n | t | f | e | l | s | w | h | r | u | Token jika berhenti di sini |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| →q0 | q1 | | | | q5 | | | q9 | | q14 | | – |
| q1 | | q2 | | q4 | | | | | | | | – |
| q2 | | | q3 | | | | | | | | | – |
| *q3 | | | | | | | | | | | | KW_INT |
| *q4 | | | | | | | | | | | | KW_IF |
| q5 | | | | | | q6 | | | | | | – |
| q6 | | | | | | | q7 | | | | | – |
| q7 | | | | | q8 | | | | | | | – |
| *q8 | | | | | | | | | | | | KW_ELSE |
| q9 | | | | | | | | | q10 | | | – |
| q10 | q11 | | | | | | | | | | | – |
| q11 | | | | | | q12 | | | | | | – |
| q12 | | | | | q13 | | | | | | | – |
| *q13 | | | | | | | | | | | | KW_WHILE |
| q14 | | | | | q15 | | | | | | | – |
| q15 | | | q16 | | | | | | | | | – |
| q16 | | | | | | | | | | | q17 | – |
| q17 | | | | | | | | | | q18 | | – |
| q18 | | q19 | | | | | | | | | | – |
| *q19 | | | | | | | | | | | | KW_RETURN |

Sel kosong berarti transisi ke dead state. Keyword bersifat *case-sensitive*, jadi `Int` atau `IF` ditolak DFA ini (lalu diterima sebagai `ID`).

## 2. dfaIdentifier

Pola: diawali huruf atau `_`, diikuti 0 atau lebih huruf, digit, atau `_`.

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|"a-z, A-Z, _"| q1(((q1)))
    q1 -->|"a-z, A-Z, 0-9, _"| q1
```

| State | huruf | `_` | digit | lainnya |
|---|---|---|---|---|
| →q0 | q1 | q1 | ∅ | ∅ |
| *q1 | q1 | q1 | q1 | ∅ |

Contoh: `total` dan `_x1` diterima. `2total` ditolak karena karakter pertama digit.

## 3. dfaInteger

Pola: satu atau lebih digit.

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|"0-9"| q1(((q1)))
    q1 -->|"0-9"| q1
```

| State | digit | lainnya |
|---|---|---|
| →q0 | q1 | ∅ |
| *q1 | q1 | ∅ |

Contoh: `0` dan `100` diterima. `3.14` ditolak (`.` tidak punya transisi), begitu juga `2total`.

## 4. dfaAssignOp

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|"="| q1(((q1)))
```

| State | `=` | lainnya |
|---|---|---|
| →q0 | q1 | ∅ |
| *q1 | ∅ | ∅ |

`==` ditolak karena q1 tidak punya transisi untuk `=`.

## 5. dfaRelOp

Menerima `==`, `!=`, `<`, `>`, `<=`, `>=`. State q1 (`=`) dan q3 (`!`) **bukan** state akhir, sehingga `=` tunggal dan `!` tunggal ditolak.

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|"="| q1
    q1 -->|"="| q2(((q2)))
    q0 -->|"!"| q3
    q3 -->|"="| q4(((q4)))
    q0 -->|"#60;"| q5(((q5)))
    q5 -->|"="| q6(((q6)))
    q0 -->|"#62;"| q7(((q7)))
    q7 -->|"="| q8(((q8)))
```

| State | `=` | `!` | `<` | `>` | Lexeme yang diterima |
|---|---|---|---|---|---|
| →q0 | q1 | q3 | q5 | q7 | – |
| q1 | q2 | ∅ | ∅ | ∅ | – |
| *q2 | ∅ | ∅ | ∅ | ∅ | `==` |
| q3 | q4 | ∅ | ∅ | ∅ | – |
| *q4 | ∅ | ∅ | ∅ | ∅ | `!=` |
| *q5 | q6 | ∅ | ∅ | ∅ | `<` |
| *q6 | ∅ | ∅ | ∅ | ∅ | `<=` |
| *q7 | q8 | ∅ | ∅ | ∅ | `>` |
| *q8 | ∅ | ∅ | ∅ | ∅ | `>=` |

## 6. dfaArithOp

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|"+, -, *, /"| q1(((q1)))
```

| State | `+` `-` `*` `/` | lainnya |
|---|---|---|
| →q0 | q1 | ∅ |
| *q1 | ∅ | ∅ |

## 7. dfaDelimiter

Setiap state akhir menghasilkan token yang berbeda.

```mermaid
flowchart LR
    S([start]) --> q0
    q0 -->|"("| q1(((q1 LPAREN)))
    q0 -->|")"| q2(((q2 RPAREN)))
    q0 -->|"#123;"| q3(((q3 LBRACE)))
    q0 -->|"#125;"| q4(((q4 RBRACE)))
    q0 -->|","| q5(((q5 COMMA)))
    q0 -->|"#59;"| q6(((q6 SEMI)))
```

| State | `(` | `)` | `{` | `}` | `,` | `;` | Token |
|---|---|---|---|---|---|---|---|
| →q0 | q1 | q2 | q3 | q4 | q5 | q6 | – |
| *q1 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | LPAREN |
| *q2 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | RPAREN |
| *q3 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | LBRACE |
| *q4 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | RBRACE |
| *q5 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | COMMA |
| *q6 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | SEMI |

---

## Contoh penelusuran

Lexeme `2total`:

| DFA | Jejak | Hasil |
|---|---|---|
| dfaKeyword | q0 --2--> ∅ | Reject |
| dfaIdentifier | q0 --2--> ∅ | Reject |
| dfaInteger | q0 --2--> q1 --t--> ∅ | Reject |
| dfaAssignOp, dfaRelOp, dfaArithOp, dfaDelimiter | q0 --2--> ∅ | Reject |

Semua menolak, sehingga program langsung mencetak `Syntax Error` tanpa masuk ke CYK.
