#include "loans.h"

#define LOAN_DAYS 7

bool is_lent(const struct tool *tool) {
    return tool->person[0] != '\0';
}

int due_day(const struct tool *tool) {
    return tool->lent_on + LOAN_DAYS;
}

int days_late(const struct tool *tool, int day) {
    int late = day - due_day(tool);
    return late > 0 ? late : 0;
}
