#include "wind.h"

#include <math.h>

double wind_speed(double east, double north) {
    return sqrt(east * east + north * north);
}
