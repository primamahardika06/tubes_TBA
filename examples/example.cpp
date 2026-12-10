int compute_total(int n, int limit) {
    int total = 0;
    while (n > 0) {
        if (n < limit) {
            total = total + (n * 2);
        } else {
            total = total + n;
        }
        n = n - 1;
    }
    return total;
}
