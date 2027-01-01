#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

struct Act {
    std::string title;
    int minutes; // after midnight
};

// Returns the minutes after midnight, or -1 if the text is no time.
int to_minutes(const std::string& text) {
    auto colon = text.find(':');
    if (colon == std::string::npos) {
        return -1;
    }
    try {
        int hours = std::stoi(text.substr(0, colon));
        int minutes = std::stoi(text.substr(colon + 1));
        return hours * 60 + minutes;
    } catch (const std::invalid_argument&) {
        return -1;
    }
}

void print_act(const Act& act) {
    int minutes = act.minutes % 60;
    std::cout << act.minutes / 60 << ":" << (minutes < 10 ? "0" : "") << minutes << " " << act.title << "\n";
}

int main() {
    int delay = 0;
    std::cin >> delay;
    std::string line;
    std::getline(std::cin, line);

    std::vector<Act> acts;
    while (std::getline(std::cin, line)) {
        auto space = line.find(' ');
        int minutes = to_minutes(line.substr(0, space));
        if (minutes == -1) {
            std::cout << "skipped: " << line << "\n";
            continue;
        }
        acts.push_back({line.substr(space + 1), minutes});
    }
    if (acts.empty()) {
        std::cout << "no acts\n";
        return 0;
    }

    const Act* first = &acts[0];
    for (const Act& act : acts) {
        if (act.minutes < first->minutes) {
            first = &act;
        }
    }
    std::cout << "first: " << first->title << "\n";

    for (Act& act : acts) {
        act.minutes += delay;
    }
    for (const Act& act : acts) {
        print_act(act);
    }
}
