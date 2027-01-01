#include "tariff/tariff.h"

#ifndef TARIFF_CENTS_PER_KG
#define TARIFF_CENTS_PER_KG 0
#endif

namespace tariff {

int price_in_cents(int kilos) {
    return kilos * TARIFF_CENTS_PER_KG;
}

}
