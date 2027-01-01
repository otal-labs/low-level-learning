#include <iostream>
#include <ranges>
#include <string>
#include <vector>

struct Sound {
    int second = 0;
    int decibel = 0;
};

int main() {
    int limit = 0;
    int count = 0;
    std::cin >> limit >> count;

    std::vector<Sound> sounds;
    Sound next;
    while (std::cin >> next.second >> next.decibel) {
        sounds.push_back(next);
    }

    // TODO: build the pipeline
    for (const Sound& sound : sounds) {
        std::cout << sound.second << "\n";
    }
}
