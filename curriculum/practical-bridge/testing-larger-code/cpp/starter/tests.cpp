#include "tests.h"

bool tests_pass(ShortenFunction* shorten) {
    if (shorten("Railway station", 10) != "Railway...") {
        return false;
    }
    // TODO: think of the texts and widths that a wrong version would get wrong.
    return true;
}
