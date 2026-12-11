# Rancangan DFA (Referensi untuk STD Manual)

Dokumen ini adalah referensi untuk menggambar **State Transition Diagram (STD)** kelima DFA secara manual. Isinya sama persis dengan implementasi di `dfa.go`.

Setiap string hasil Split diuji ke 5 DFA berikut **secara berurutan**. DFA pertama yang menerima menentukan tokennya. Jika semua DFA menolak, program mencetak `Syntax Error`.

| Prioritas | Fungsi | Token |
|---|---|---|
| 1 | `dfaVariable` | VAR |
| 2 | `dfaInteger` | INT_LIT |
| 3 | `dfaAssignOp` | ASSIGN |
| 4 | `dfaArithOp` | ARITH_OP |
| 5 | `dfaDelimiter` | LPAREN, RPAREN, SEMI |

Kelima DFA tidak ada yang tumpang tindih (tidak ada string yang diterima lebih dari satu DFA). Jadi urutan prioritas di sini hanya menentukan urutan pengecekan, bukan hasil akhirnya.

## Panduan menggambar STD

| Elemen | Cara menggambar |
|---|---|
| State awal (q0) | Lingkaran dengan panah masuk tanpa asal, diberi tulisan "start" |
| State biasa | Lingkaran tunggal |
| State akhir (accept) | Lingkaran ganda |
| Transisi | Panah antar-state, diberi label karakter yang dibaca |
| Loop | Panah melengkung yang kembali ke state yang sama |
| Dead state (∅) | Boleh tidak digambar. Cukup tulis catatan: "karakter yang tidak punya transisi menuju dead state (rejected)" |

Untuk menghemat tempat, label transisi boleh berupa kelompok karakter, misalnya `a-z, A-Z, _` atau `0-9`, tidak perlu satu panah per huruf.

---

## 1. dfaVariable → VAR

Pola: diawali huruf atau `_`, diikuti 0 atau lebih huruf, digit, atau `_`.

**Definisi formal:**
- Q = {q0, q1}
- Σ = {a–z, A–Z, 0–9, _}
- q0 = state awal
- F = {q1}

```mermaid
flowchart LR
    S([start]) --> q0((q0))
    q0 -->|"a-z, A-Z, _"| q1(((q1)))
    q1 -->|"a-z, A-Z, 0-9, _"| q1
```

| δ | huruf | `_` | digit | lainnya |
|---|---|---|---|---|
| →q0 | q1 | q1 | ∅ | ∅ |
| *q1 | q1 | q1 | q1 | ∅ |

| String | Jejak | Hasil |
|---|---|---|
| `total` | q0 →t→ q1 →o→ q1 →t→ q1 →a→ q1 →l→ q1 | diterima (q1 state akhir) |
| `_z1` | q0 →_→ q1 →z→ q1 →1→ q1 | diterima |
| `2total` | q0 →2→ ∅ | ditolak (huruf pertama digit) |

## 2. dfaInteger → INT_LIT

Pola: satu atau lebih digit.

**Definisi formal:** Q = {q0, q1}, Σ = {0–9}, q0 = state awal, F = {q1}

```mermaid
flowchart LR
    S([start]) --> q0((q0))
    q0 -->|"0-9"| q1(((q1)))
    q1 -->|"0-9"| q1
```

| δ | digit | lainnya |
|---|---|---|
| →q0 | q1 | ∅ |
| *q1 | q1 | ∅ |

| String | Jejak | Hasil |
|---|---|---|
| `500` | q0 →5→ q1 →0→ q1 →0→ q1 | diterima |
| `3.14` | q0 →3→ q1 →.→ ∅ | ditolak (`.` tidak punya transisi) |
| `2total` | q0 →2→ q1 →t→ ∅ | ditolak |

## 3. dfaAssignOp → ASSIGN

Pola: tepat satu karakter `=`.

**Definisi formal:** Q = {q0, q1}, Σ = {=}, q0 = state awal, F = {q1}

```mermaid
flowchart LR
    S([start]) --> q0((q0))
    q0 -->|"="| q1(((q1)))
```

| δ | `=` | lainnya |
|---|---|---|
| →q0 | q1 | ∅ |
| *q1 | ∅ | ∅ |

q1 tidak punya transisi keluar, jadi string yang lebih panjang dari satu karakter langsung ditolak. Catatan: Splitter memotong `=` satu per satu, sehingga `==` menjadi dua string `=` dan `=`.

## 4. dfaArithOp → ARITH_OP

Pola: tepat satu karakter dari `+`, `-`, `*`, `/`.

**Definisi formal:** Q = {q0, q1}, Σ = {+, −, *, /}, q0 = state awal, F = {q1}

```mermaid
flowchart LR
    S([start]) --> q0((q0))
    q0 -->|"+, -, *, /"| q1(((q1)))
```

| δ | `+` | `-` | `*` | `/` | lainnya |
|---|---|---|---|---|---|
| →q0 | q1 | q1 | q1 | q1 | ∅ |
| *q1 | ∅ | ∅ | ∅ | ∅ | ∅ |

## 5. dfaDelimiter → LPAREN, RPAREN, SEMI

Pola: tepat satu karakter dari `(`, `)`, `;`. Setiap state akhir menghasilkan token yang berbeda, jadi saat menggambar, tulis nama tokennya di dekat setiap state akhir.

**Definisi formal:** Q = {q0, q1, q2, q3}, Σ = {(, ), ;}, q0 = state awal, F = {q1, q2, q3}

```mermaid
flowchart LR
    S([start]) --> q0((q0))
    q0 -->|"("| q1(((q1 LPAREN)))
    q0 -->|")"| q2(((q2 RPAREN)))
    q0 -->|"#59;"| q3(((q3 SEMI)))
```

| δ | `(` | `)` | `;` | lainnya | Token |
|---|---|---|---|---|---|
| →q0 | q1 | q2 | q3 | ∅ | – |
| *q1 | ∅ | ∅ | ∅ | ∅ | LPAREN |
| *q2 | ∅ | ∅ | ∅ | ∅ | RPAREN |
| *q3 | ∅ | ∅ | ∅ | ∅ | SEMI |

---

## Contoh penelusuran lengkap

**acc.cpp:** `total = ( ( harga + 500 ) * jumlah ) ;`

| String | DFA yang menerima | Token |
|---|---|---|
| `total` | dfaVariable | VAR |
| `=` | dfaAssignOp | ASSIGN |
| `(` | dfaDelimiter | LPAREN |
| `(` | dfaDelimiter | LPAREN |
| `harga` | dfaVariable | VAR |
| `+` | dfaArithOp | ARITH_OP |
| `500` | dfaInteger | INT_LIT |
| `)` | dfaDelimiter | RPAREN |
| `*` | dfaArithOp | ARITH_OP |
| `jumlah` | dfaVariable | VAR |
| `)` | dfaDelimiter | RPAREN |
| `;` | dfaDelimiter | SEMI |

Output: `[VAR, ASSIGN, LPAREN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, RPAREN, SEMI]`

**rej.cpp:** `2total = 10 + 3.14;`

String pertama, `2total`, diuji ke semua DFA:

| DFA | Jejak | Hasil |
|---|---|---|
| dfaVariable | q0 →2→ ∅ | rejected |
| dfaInteger | q0 →2→ q1 →t→ ∅ | rejected |
| dfaAssignOp | q0 →2→ ∅ | rejected |
| dfaArithOp | q0 →2→ ∅ | rejected |
| dfaDelimiter | q0 →2→ ∅ | rejected |

Semua DFA menolak, sehingga proses berhenti dan output-nya `Syntax Error`. String `3.14` sebenarnya juga akan ditolak, tetapi tidak sempat diuji karena proses sudah berhenti di `2total`.
