#include "tests.h"

#include <string>
#include <vector>

struct Example {
    std::string text;
    int width;
    std::string want;
};

bool tests_pass(ShortenFunction* shorten) {
    const std::vector<Example> examples = {
        {"Railway station", 10, "Railway..."},
        // around the border between fitting and not
        {"Harbour", 8, "Harbour"},
        {"Harbour", 7, "Harbour"},
        {"Harbour", 6, "Har..."},
        // narrow columns
        {"Harbour", 4, "H..."},
        {"Harbour", 3, "..."},
        {"Harbour", 2, ".."},
        {"Harbour", 1, "."},
        {"Harbour", 0, ""},
        // short texts in narrow columns
        {"Zoo", 3, "Zoo"},
        {"Zoo", 2, ".."},
        {"A", 1, "A"},
        {"", 0, ""},
        {"", 5, ""},
        // the cut falls on a space
        {"Old mill", 7, "Old ..."},
    };
    for (const Example& e : examples) {
        if (shorten(e.text, e.width) != e.want) {
            return false;
        }
    }
    return true;
}
