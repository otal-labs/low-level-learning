#include <algorithm>
#include <iostream>
#include <ranges>
#include <string>
#include <vector>

struct Sound {
    int second = 0;
    int decibel = 0;
};

std::string clock_time(int second) {
    const std::string rest = std::to_string(second % 60);
    return std::to_string(second / 60) + (rest.size() < 2 ? ":0" : ":") + rest;
}

int main() {
    int limit = 0;
    int count = 0;
    std::cin >> limit >> count;

    std::vector<Sound> sounds;
    Sound next;
    while (std::cin >> next.second >> next.decibel) {
        sounds.push_back(next);
    }

    auto silent = [](const Sound& sound) { return sound.decibel == 0; };
    auto too_loud = [limit](const Sound& sound) { return sound.decibel > limit; };
    auto when = [](const Sound& sound) { return clock_time(sound.second); };

    auto loud = sounds | std::views::drop_while(silent) | std::views::filter(too_loud);
    for (const std::string& time : loud | std::views::transform(when) | std::views::take(count)) {
        std::cout << time << "\n";
    }

    if (!sounds.empty()) {
        const Sound& top = *std::ranges::max_element(sounds, {}, &Sound::decibel);
        std::cout << "loudest " << top.decibel << " at " << clock_time(top.second) << "\n";
    }
}
