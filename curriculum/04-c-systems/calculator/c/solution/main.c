#include <ctype.h>
#include <stdio.h>
#include <string.h>

enum error { NONE, SYNTAX, DIVISION_BY_ZERO };

struct parser {
    const char *p;         // the next character
    enum error error;      // what went wrong first
    const char *error_at;  // where that was
};

static long expression(struct parser *in);

// fail remembers the first error and its place.
static void fail(struct parser *in, enum error error) {
    if (in->error == NONE) {
        in->error = error;
        in->error_at = in->p;
    }
}

// peek skips spaces and returns the next character without taking it.
static char peek(struct parser *in) {
    while (*in->p == ' ') {
        in->p++;
    }
    return *in->p;
}

static long number(struct parser *in) {
    long value = 0;
    while (isdigit((unsigned char)*in->p)) {
        value = value * 10 + (*in->p - '0');
        in->p++;
    }
    return value;
}

// factor = number, or "(" expression ")", or "-" factor
static long factor(struct parser *in) {
    char c = peek(in);
    if (isdigit((unsigned char)c)) {
        return number(in);
    }
    if (c == '-') {
        in->p++;
        return -factor(in);
    }
    if (c != '(') {
        fail(in, SYNTAX);
        return 0;
    }
    in->p++;
    long value = expression(in);
    if (peek(in) == ')') {
        in->p++;
    } else {
        fail(in, SYNTAX);
    }
    return value;
}

// term = factor, then any number of times: "*" or "/", factor
static long term(struct parser *in) {
    long value = factor(in);
    while (in->error == NONE) {
        char c = peek(in);
        if (c != '*' && c != '/') {
            break;
        }
        in->p++;
        long right = factor(in);
        if (c == '*') {
            value *= right;
        } else if (right != 0) {
            value /= right;
        } else {
            fail(in, DIVISION_BY_ZERO);  // ignored when right is 0 because of an error
        }
    }
    return value;
}

// expression = term, then any number of times: "+" or "-", term
static long expression(struct parser *in) {
    long value = term(in);
    while (in->error == NONE) {
        char c = peek(in);
        if (c != '+' && c != '-') {
            break;
        }
        in->p++;
        long right = term(in);
        value = c == '+' ? value + right : value - right;
    }
    return value;
}

static void calculate(const char *line) {
    struct parser in = {.p = line};
    long value = expression(&in);
    if (peek(&in) != '\0') {
        fail(&in, SYNTAX);
    }
    switch (in.error) {
    case NONE:
        printf("%ld\n", value);
        break;
    case SYNTAX:
        printf("error at %d\n", (int)(in.error_at - line) + 1);
        break;
    case DIVISION_BY_ZERO:
        printf("division by zero\n");
        break;
    }
}

int main(void) {
    char line[202];
    while (fgets(line, sizeof line, stdin) != NULL) {
        line[strcspn(line, "\n")] = '\0';  // cut off the end of the line
        calculate(line);
    }
    return 0;
}
