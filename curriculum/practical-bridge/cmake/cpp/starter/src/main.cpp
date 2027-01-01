#include <iostream>
#include <string>

#include "tariff/tariff.h"

#ifndef APP_VERSION
#define APP_VERSION "unknown"
#endif

int main(int argc, char* argv[]) {
    if (argc > 1) {
        for (int i = 1; i < argc; i++) {
            std::cout << tariff::price_in_cents(std::stoi(argv[i])) << "\n";
        }
        return 0;
    }

    std::cout << "version " << APP_VERSION << "\n";

#if __cplusplus >= 202002L
    std::cout << "C++20 or later: yes\n";
#else
    std::cout << "C++20 or later: no\n";
#endif

#ifdef NDEBUG
    std::cout << "release build: yes\n";
#else
    std::cout << "release build: no\n";
#endif

#ifdef TARIFF_CENTS_PER_KG
    std::cout << "sees the tariff's secret: yes\n";
#else
    std::cout << "sees the tariff's secret: no\n";
#endif

    std::cout << "3 kg cost " << tariff::price_in_cents(3) << " cents\n";
}
