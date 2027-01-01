#include <iostream>

// grown returns a new piece with room for new_count numbers, with the first count copied from old.
int* grown(const int* old, int count, int new_count) {
    int* bigger = new int[new_count]();  // the () at the end sets them all to 0
    // TODO: copy the old numbers
    (void)old;
    (void)count;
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
    // TODO: read the second count, make room with grown, and read the rest
    // TODO: print all weights, the last one first
    std::cout << n << " parcels\n";
    delete[] weights;
}
