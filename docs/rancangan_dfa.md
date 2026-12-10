# Rancangan DFA (Lexical Analyzer)

Setiap DFA didefinisikan sebagai M = (Q, Σ, δ, q0, F). State `∅` adalah *dead state*: begitu masuk ke sana, lexeme langsung ditolak. Sebuah lexeme **diterima** jika setelah seluruh karakternya dibaca, DFA berada di state final (F).

Lexeme dicoba ke 7 DFA secara berurutan (prioritas 1 → 7). DFA pertama yang menerima menentukan tokennya. Jika ketujuhnya menolak → `Syntax Error`.

| Prioritas | Fungsi | Token |
|---|---|---|
| 1 | `dfaKeyword` | KW_INT, KW_IF, KW_ELSE, KW_WHILE, KW_RETURN |
| 2 | `dfaIdentifier` | ID |
| 3 | `dfaInteger` | INT_LIT |
| 4 | `dfaAssignOp` | ASSIGN |
| 5 | `dfaRelOp` | REL_OP |
| 6 | `dfaArithOp` | ARITH_OP |
| 7 | `dfaDelimiter` | LPAREN, RPAREN, LBRACE, RBRACE, COMMA, SEMI |

Karena `dfaKeyword` dicek lebih dulu, `int` menjadi KW_INT, bukan ID. Lexeme seperti `integer` atau `If` ditolak `dfaKeyword` lalu diterima `dfaIdentifier` → ID.

---

## 1. dfaKeyword

- Q = {q0 … q19}, q0 = q0
- F = {q3 (KW_INT), q4 (KW_IF), q8 (KW_ELSE), q13 (KW_WHILE), q19 (KW_RETURN)}
- Semua transisi yang tidak tercantum menuju ∅.

| State | i | n | t | f | e | l | s | w | h | r | u | Final |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| q0 | q1 | | | | q5 | | | q9 | | q14 | | |
| q1 | | q2 | | q4 | | | | | | | | |
| q2 | | | q3 | | | | | | | | | |
| q3 | | | | | | | | | | | | ✔ KW_INT |
| q4 | | | | | | | | | | | | ✔ KW_IF |
| q5 | | | | | | q6 | | | | | | |
| q6 | | | | | | | q7 | | | | | |
| q7 | | | | | q8 | | | | | | | |
| q8 | | | | | | | | | | | | ✔ KW_ELSE |
| q9 | | | | | | | | | q10 | | | |
| q10 | q11 | | | | | | | | | | | |
| q11 | | | | | | q12 | | | | | | |
| q12 | | | | | q13 | | | | | | | |
| q13 | | | | | | | | | | | | ✔ KW_WHILE |
| q14 | | | | | q15 | | | | | | | |
| q15 | | | q16 | | | | | | | | | |
| q16 | | | | | | | | | | | q17 | |
| q17 | | | | | | | | | | q18 | | |
| q18 | | q19 | | | | | | | | | | |
| q19 | | | | | | | | | | | | ✔ KW_RETURN |

```mermaid
stateDiagram-v2
    direction LR
    [*] --> q0
    q0 --> q1: i
    q1 --> q2: n
    q2 --> q3: t
    q1 --> q4: f
    q0 --> q5: e
    q5 --> q6: l
    q6 --> q7: s
    q7 --> q8: e
    q0 --> q9: w
    q9 --> q10: h
    q10 --> q11: i
    q11 --> q12: l
    q12 --> q13: e
    q0 --> q14: r
    q14 --> q15: e
    q15 --> q16: t
    q16 --> q17: u
    q17 --> q18: r
    q18 --> q19: n
    q3 --> [*]
    q4 --> [*]
    q8 --> [*]
    q13 --> [*]
    q19 --> [*]
```

## 2. dfaIdentifier

Kelas karakter: **L** = huruf a–z, A–Z; **D** = digit 0–9; **U** = `_`; **O** = lainnya.

| State | L | D | U | O | Final |
|---|---|---|---|---|---|
| q0 | q1 | ∅ | q1 | ∅ | |
| q1 | q1 | q1 | q1 | ∅ | ✔ |

```mermaid
stateDiagram-v2
    direction LR
    [*] --> q0
    q0 --> q1: L, _
    q1 --> q1: L, D, _
    q1 --> [*]
```

Contoh: `2total` → q0 membaca `2` (D) → ∅ → **Reject**.

## 3. dfaInteger

| State | L | D | U | O | Final |
|---|---|---|---|---|---|
| q0 | ∅ | q1 | ∅ | ∅ | |
| q1 | ∅ | q1 | ∅ | ∅ | ✔ |

```mermaid
stateDiagram-v2
    direction LR
    [*] --> q0
    q0 --> q1: D
    q1 --> q1: D
    q1 --> [*]
```

Contoh: `3.14` → q1 membaca `.` (O) → ∅ → **Reject**.

## 4. dfaAssignOp

| State | = | Final |
|---|---|---|
| q0 | q1 | |
| q1 | ∅ | ✔ |

## 5. dfaRelOp

| State | = | ! | < | > | Final |
|---|---|---|---|---|---|
| q0 | q1 | q3 | q5 | q6 | |
| q1 | q2 | ∅ | ∅ | ∅ | |
| q2 | ∅ | ∅ | ∅ | ∅ | ✔ `==` |
| q3 | q4 | ∅ | ∅ | ∅ | |
| q4 | ∅ | ∅ | ∅ | ∅ | ✔ `!=`, `<=`, `>=` |
| q5 | q4 | ∅ | ∅ | ∅ | ✔ `<` |
| q6 | q4 | ∅ | ∅ | ∅ | ✔ `>` |

q1 (`=` tunggal) dan q3 (`!` tunggal) **bukan** state final, sehingga `=` ditolak di sini (sudah diterima lebih dulu oleh dfaAssignOp) dan `!` tunggal **wajib Reject**.

```mermaid
stateDiagram-v2
    direction LR
    [*] --> q0
    q0 --> q1: =
    q1 --> q2: =
    q0 --> q3: !
    q3 --> q4: =
    q0 --> q5: <
    q0 --> q6: >
    q5 --> q4: =
    q6 --> q4: =
    q2 --> [*]
    q4 --> [*]
    q5 --> [*]
    q6 --> [*]
```

## 6. dfaArithOp

| State | + | - | * | / | Final |
|---|---|---|---|---|---|
| q0 | q1 | q1 | q1 | q1 | |
| q1 | ∅ | ∅ | ∅ | ∅ | ✔ ARITH_OP |

## 7. dfaDelimiter

| State | ( | ) | { | } | , | ; | Final |
|---|---|---|---|---|---|---|---|
| q0 | q1 | q2 | q3 | q4 | q5 | q6 | |
| q1 | | | | | | | ✔ LPAREN |
| q2 | | | | | | | ✔ RPAREN |
| q3 | | | | | | | ✔ LBRACE |
| q4 | | | | | | | ✔ RBRACE |
| q5 | | | | | | | ✔ COMMA |
| q6 | | | | | | | ✔ SEMI |

---

## Implementasi

Di `dfa.go`, setiap DFA adalah struct `DFA{start, accept, delta}`:

- `dfaKeyword`, `dfaAssignOp`, `dfaRelOp`, `dfaArithOp`, `dfaDelimiter` memakai tabel transisi `map[state]map[karakter]state` (persis tabel di atas).
- `dfaIdentifier` dan `dfaInteger` memakai tabel `[state][kelas karakter]` agar tidak perlu menulis 63 kolom karakter satu per satu.
- `DFA.Run` membaca lexeme karakter demi karakter; transisi yang tidak ada → dead state → langsung `false`.
- Tidak ada `regexp` yang diimpor.

## Splitter (Tahap 1)

Splitter (`splitter.go`) membaca source code per karakter:

| Karakter | Aksi |
|---|---|
| `' '`, `\t`, `\n`, `\r` | akhiri lexeme yang sedang dibangun, karakter dibuang |
| `( ) { } , ; + - * /` | akhiri lexeme, simbol jadi lexeme sendiri |
| `= ! < >` | akhiri lexeme; jika karakter berikutnya `=`, ambil 2 karakter (`==`, `!=`, `<=`, `>=`), selain itu 1 karakter |
| lainnya | ditambahkan ke lexeme yang sedang dibangun (sehingga `2total`, `3.14` tetap utuh) |
