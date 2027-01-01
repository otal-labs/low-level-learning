#include <iostream>
#include <string>

#include "commands.h"
#include "store.h"

int main() {
    Store store;
    std::string line;
    while (std::getline(std::cin, line)) {
        run_command(store, line);
    }
}
