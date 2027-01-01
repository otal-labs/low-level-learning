#include <iostream>
#include <span>
#include <vector>

std::vector<int> running_totals(std::span<const int> changes) {
    std::vector<int> totals;
    int sum = 0;
    for (int change : changes) {
        sum += change;
        totals.push_back(sum);
    }
    return totals;
}

int main() {
    int n = 0;
    if (!(std::cin >> n)) {
        return 1;
    }
    std::vector<int> changes(n);
    for (int i = 0; i < n; ++i) {
        std::cin >> changes[i];
    }
    std::vector<int> totals = running_totals(changes);
    for (int i = 0; i < n; ++i) {
        if (i > 0) {
            std::cout << " ";
        }
        std::cout << totals[i];
    }
    std::cout << "\n";
    if (n == 0) {
        std::cout << "highest: none\n";
        return 0;
    }
    int highest = totals[0];
    for (int total : totals) {
        if (total > highest) {
            highest = total;
        }
    }
    std::cout << "highest: " << highest << "\n";
}
