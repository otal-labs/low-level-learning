#include <atomic>
#include <cstddef>
#include <iostream>
#include <string>
#include <vector>

#include "pool.hpp"

// This file is finished. It makes one job for each text, and some jobs make further jobs.
int main() {
    std::vector<std::string> texts;
    std::string text;
    while (std::getline(std::cin, text)) {
        texts.push_back(text);
    }

    std::vector<int> vowels(texts.size());
    std::atomic<int> long_texts = 0;
    {
        Pool pool(3);
        for (std::size_t i = 0; i < texts.size(); i++) {
            pool.submit([&, i] {
                for (char c : texts[i]) {
                    if (std::string("aeiou").find(c) != std::string::npos) {
                        vowels[i]++;
                    }
                }
                if (texts[i].size() > 10) {
                    pool.submit([&long_texts] { long_texts++; });
                }
            });
        }
    }

    for (std::size_t i = 0; i < texts.size(); i++) {
        std::cout << vowels[i] << " " << texts[i] << "\n";
    }
    std::cout << texts.size() << " texts, " << long_texts << " of them long\n";
}
