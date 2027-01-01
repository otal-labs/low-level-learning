#include <iostream>
#include <string>
#include <unordered_map>
#include <vector>

int main() {
    // TODO: how do you keep the count of each word, and how the order in which the words first came?
    std::unordered_map<std::string, int> counts;

    std::string word;
    while (std::cin >> word) {
    }

    std::cout << counts.size() << " different words\n";
}
