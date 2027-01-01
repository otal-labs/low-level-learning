#include "tests.h"

bool tests_pass(parse_time_function *parse_time) {
    if (parse_time("7:05") != 425) {
        return false;
    }
    // TODO: think of the times that a wrong version would get wrong.
    return true;
}
