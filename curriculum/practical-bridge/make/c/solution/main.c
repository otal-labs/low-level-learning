#include <stdio.h>
#include <string.h>

#include "rebuild.h"
#include "report.h"
#include "wind.h"

int main(int argc, char *argv[]) {
    if (argc == 3 && strcmp(argv[1], "rebuild") == 0) {
        return print_rebuilt(argv[2]);
    }
    report_version();
    report_wind(wind_speed(3.0, 4.0));
    return 0;
}
