#include <iostream>
#include <map>
#include <sstream>
#include <stdexcept>
#include <string>
#include <vector>

using Shelf = std::map<std::string, int>;

struct Step {
    std::string item;
    int change = 0;
};

// Applies all steps, or none. Throws std::runtime_error if a step takes more than there is.
void carry_out(Shelf& shelf, const std::vector<Step>& steps) {
    // TODO: this never checks anything
    for (const Step& step : steps) {
        shelf[step.item] += step.change;
    }
}

// Reads pairs of a word and a number from a line. An istringstream reads from a text the way
// std::cin reads from the keyboard.
std::vector<Step> read_steps(const std::string& line) {
    std::istringstream in(line);
    std::vector<Step> steps;
    Step next;
    while (in >> next.item >> next.change) {
        steps.push_back(next);
    }
    return steps;
}

int main() {
    Shelf shelf;
    std::string line;
    while (std::getline(std::cin, line)) {
        // TODO: catch what carry_out throws, print it, and go on with the next line
        carry_out(shelf, read_steps(line));
        std::cout << "done\n";
    }
    for (const auto& [item, count] : shelf) {
        std::cout << item << " " << count << "\n";
    }
}
