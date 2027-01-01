#include "commands.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "loans.h"

#define MAX_WORDS 4

struct command {
    const char *name;
    const char *arguments;
    int argument_count;
    void (*run)(struct store *store, char *words[]); // words[0] is the first argument
};

// Returns the tool, or prints that there is none and returns NULL.
static struct tool *find_or_complain(struct store *store, const char *name) {
    struct tool *tool = store_find(store, name);
    if (tool == NULL) {
        printf("no such tool: %s\n", name);
    }
    return tool;
}

static void add(struct store *store, char *words[]) {
    if (store_add(store, words[0]) == NULL) {
        printf("%s cannot be added\n", words[0]);
        return;
    }
    printf("%s is in the club\n", words[0]);
}

static void lend(struct store *store, char *words[]) {
    struct tool *tool = find_or_complain(store, words[0]);
    if (tool == NULL) {
        return;
    }
    if (is_lent(tool)) {
        printf("%s is already lent\n", tool->name);
        return;
    }
    snprintf(tool->person, sizeof tool->person, "%s", words[1]);
    tool->lent_on = atoi(words[2]);
    printf("%s is lent to %s\n", tool->name, tool->person);
}

static void take_back(struct store *store, char *words[]) {
    struct tool *tool = find_or_complain(store, words[0]);
    if (tool == NULL) {
        return;
    }
    if (!is_lent(tool)) {
        printf("%s is not lent\n", tool->name);
        return;
    }
    int late = days_late(tool, atoi(words[1]));
    tool->person[0] = '\0';
    if (late > 0) {
        printf("%s is back, %d days late\n", tool->name, late);
    } else {
        printf("%s is back\n", tool->name);
    }
}

static void list(struct store *store, char *words[]) {
    int today = atoi(words[0]);
    for (int i = 0; i < store->count; i++) {
        const struct tool *tool = &store->tools[i];
        if (!is_lent(tool)) {
            printf("%s: free\n", tool->name);
        } else if (days_late(tool, today) > 0) {
            printf("%s: %s, %d days late\n", tool->name, tool->person, days_late(tool, today));
        } else {
            printf("%s: %s until %d\n", tool->name, tool->person, due_day(tool));
        }
    }
}

static void help(struct store *store, char *words[]);

static const struct command commands[] = {
    {"add", "TOOL", 1, add},
    {"lend", "TOOL PERSON DAY", 3, lend},
    {"return", "TOOL DAY", 2, take_back},
    {"list", "DAY", 1, list},
    {"help", "", 0, help},
};
static const int command_count = sizeof commands / sizeof commands[0];

static void print_usage(const struct command *c) {
    printf("%s%s%s\n", c->name, c->argument_count > 0 ? " " : "", c->arguments);
}

static void help(struct store *store, char *words[]) {
    (void)store;
    (void)words;
    for (int i = 0; i < command_count; i++) {
        print_usage(&commands[i]);
    }
}

void run_command(struct store *store, char *line) {
    char *words[MAX_WORDS];
    int count = 0;
    // strtok cuts the line at spaces, and gives the next word with each call.
    for (char *word = strtok(line, " \n"); word != NULL && count < MAX_WORDS; word = strtok(NULL, " \n")) {
        words[count] = word;
        count++;
    }
    if (count == 0) {
        return;
    }
    for (int i = 0; i < command_count; i++) {
        if (strcmp(commands[i].name, words[0]) != 0) {
            continue;
        }
        if (count - 1 != commands[i].argument_count) {
            printf("usage: ");
            print_usage(&commands[i]);
            return;
        }
        commands[i].run(store, words + 1);
        return;
    }
    printf("unknown command: %s\n", words[0]);
}
