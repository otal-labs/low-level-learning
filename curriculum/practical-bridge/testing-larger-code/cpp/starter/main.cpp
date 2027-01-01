#include <exception>
#include <iostream>
#include <string>

#include "tests.h"
#include "variants.h"

bool passes(ShortenFunction* version) {
    try {
        return tests_pass(version);
    } catch (const std::exception&) {
        return false;
    }
}

int main(int argc, char* argv[]) {
    std::cout << "right version: " << (passes(right_version) ? "passes" : "fails") << "\n";
    if (argc == 2 && std::string(argv[1]) == "right") {
        return 0;
    }
    int caught = 0;
    for (ShortenFunction* version : wrong_versions) {
        if (!passes(version)) {
            caught++;
        }
    }
    std::cout << "wrong versions caught: " << caught << " of " << wrong_versions.size() << "\n";
}
