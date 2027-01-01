#include <algorithm>
#include <iostream>
#include <map>
#include <string>
#include <vector>

int main() {
    std::map<std::string, std::vector<int>> answers;
    std::string team;
    int points = 0;
    while (std::cin >> team >> points) {
        answers[team].push_back(points);
    }

    std::vector<std::string> winners;
    int most = 0;
    for (const auto& [name, scores] : answers) {
        int total = 0;
        int best = scores[0];
        for (int score : scores) {
            total += score;
            best = std::max(best, score);
        }
        std::cout << name << " " << total << ", best answer " << best << "\n";
        if (winners.empty() || total > most) {
            winners.clear();
            most = total;
        }
        if (total == most) {
            winners.push_back(name);
        }
    }

    std::cout << "winner:";
    for (const std::string& name : winners) {
        std::cout << " " << name;
    }
    std::cout << (winners.empty() ? " nobody\n" : "\n");
}
