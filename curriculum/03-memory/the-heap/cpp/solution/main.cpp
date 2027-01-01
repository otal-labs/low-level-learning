#include <iostream>

// grown returns a new piece with room for new_count numbers, with the first count copied from old.
int* grown(const int* old, int count, int new_count) {
    int* bigger = new int[new_count];
    for (int i = 0; i < count; ++i) {
        bigger[i] = old[i];
    }
    return bigger;
}

int main() {
    int n = 0;
    if (!(std::cin >> n) || n < 1) {
        return 1;
    }
    int* weights = new int[n];
    for (int i = 0; i < n; ++i) {
        std::cin >> weights[i];
    }
    int m = 0;
    std::cin >> m;

    int* more = grown(weights, n, n + m);
    delete[] weights;
    weights = more;
    for (int i = n; i < n + m; ++i) {
        std::cin >> weights[i];
    }

    std::cout << n + m << " parcels\n";
    for (int i = n + m - 1; i >= 0; --i) {
        std::cout << weights[i];
        if (i > 0) {
            std::cout << " ";
        }
    }
    std::cout << "\n";
    delete[] weights;
}
