#include <ctype.h>
#include <stdio.h>
#include <string.h>

struct parser {
    const char *p;         // the next character
    const char *error;     // what went wrong first, NULL when all is well
    const char *error_at;  // where that was
};

// fail remembers the first error and its place.
static void fail(struct parser *in, const char *reason) {
    if (in->error == NULL) {
        in->error = reason;
        in->error_at = in->p;
    }
}

static void skip_spaces(struct parser *in) {
    while (*in->p == ' ') {
        in->p++;
    }
}

static long number(struct parser *in) {
    long value = 0;
    while (isdigit((unsigned char)*in->p)) {
        value = value * 10 + (*in->p - '0');
        in->p++;
    }
    return value;
}

// TODO: factor, term, and the rest of expression
static long expression(struct parser *in) {
    skip_spaces(in);
    if (!isdigit((unsigned char)*in->p)) {
        fail(in, "syntax");
        return 0;
    }
    return number(in);
}

static void calculate(const char *line) {
    struct parser in = {.p = line};
    long value = expression(&in);
    // TODO: is something left over? And what about a division by zero?
    if (in.error != NULL) {
        printf("error at %d\n", (int)(in.error_at - line) + 1);
        return;
    }
    printf("%ld\n", value);
}

int main(void) {
    char line[202];
    while (fgets(line, sizeof line, stdin) != NULL) {
        line[strcspn(line, "\n")] = '\0';  // cut off the end of the line
        calculate(line);
    }
    return 0;
}
