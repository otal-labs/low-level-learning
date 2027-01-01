#include <iostream>
#include <string>
#include <unordered_map>
#include <vector>

int main() {
    std::unordered_map<std::string, int> counts;
    std::vector<std::string> in_order;

    std::string word;
    while (std::cin >> word) {
        int& count = counts[word];
        if (count == 0) {
            in_order.push_back(word);
        }
        ++count;
    }

    for (const std::string& known : in_order) {
        if (counts[known] > 1) {
            std::cout << known << " " << counts[known] << "\n";
        }
    }
    std::cout << counts.size() << " different words\n";
}
