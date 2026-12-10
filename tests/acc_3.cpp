int foo() { return 1; }
int bar(int a, int b) {
    int c = (a + b) * 2;
    while (c) { c = c - 1; }
    if (a == b) { return 100 / 2; } else { return ((c)); }
    if (a != b) { a = 0; }
    return c;
}
