#include "report.h"

#include <stdio.h>

#ifndef VERSION
#define VERSION 0
#endif

void report_version(void) {
    printf("version %d\n", VERSION);
}

void report_wind(double speed) {
    printf("wind %.1f m/s\n", speed);
}
