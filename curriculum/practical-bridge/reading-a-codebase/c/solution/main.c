#include <stdio.h>

#include "commands.h"
#include "store.h"

int main(void) {
    struct store store = {0};
    char line[200];
    while (fgets(line, sizeof line, stdin) != NULL) {
        run_command(&store, line);
    }
    return 0;
}
