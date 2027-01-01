# State machines

How many words does `  two   words ` have? Counting the spaces does not help, because there can be many between two
words, or none at the end. What matters is not the character but the **moment**: a word begins when a letter comes and
you were not in a word already. The same character means something else, depending on where you are. Programs that read
text are full of this, and they get messy quickly. There is an old and simple cure.

## Two states

Give each "where you are" a name. Then go through the text once, one character at a time, and ask two questions for
each: in which state am I, and what do I see?

```c run
#include <stdio.h>

enum state { OUTSIDE, IN_WORD };

int count_words(const char *text) {
    enum state state = OUTSIDE;
    int words = 0;
    for (const char *p = text; *p != '\0'; p++) {
        switch (state) {
        case OUTSIDE:
            if (*p != ' ') {
                words++;
                state = IN_WORD;
            }
            break;
        case IN_WORD:
            if (*p == ' ') {
                state = OUTSIDE;
            }
            break;
        }
    }
    return words;
}

int main(void) {
    printf("%d\n", count_words("  two   words "));
    printf("%d\n", count_words(""));
    printf("%d\n", count_words("one"));
    return 0;
}
```

```output
2
0
1
```

This is a **state machine**. It has a fixed set of states, it is in exactly one of them, and each character may move it
to another. You can draw it:

```
              not a space: count one
            ┌─────────────────────────▶
  ▶ OUTSIDE                             IN_WORD
            ◀─────────────────────────┘
                     space
```

Notice what the program does **not** remember: neither the earlier characters nor how many spaces there were. All that
matters about the past is in one small variable. That is why it works for a text of any length, even one that arrives
piece by piece.

## Drawing first

The method pays off when there are more cases. When is a text a valid price? Let us say: an optional minus sign, at
least one digit, and if there is a point, at least one digit behind it. So `12`, `-3.5` and `0.75` are valid. `.5`,
`12.`, `-` and `1.2.3` are not.

Before you write any code, ask for each position: what may come next here? Each different answer is a state.

| State | digit | `-` | `.` | end of text |
| --- | --- | --- | --- | --- |
| START | WHOLE | SIGN | no | no |
| SIGN, after the minus | WHOLE | no | no | no |
| WHOLE, in the first digits | WHOLE | no | POINT | **valid** |
| POINT, just after the point | FRACTION | no | no | no |
| FRACTION, in the last digits | FRACTION | no | no | **valid** |

The table asks you about every combination, also the ones you would have forgotten. What if the text ends right after
the point? There is a field for it. Now the code only repeats the table:

```c run
#include <ctype.h>
#include <stdio.h>

enum state { START, SIGN, WHOLE, POINT, FRACTION, BROKEN };

enum state next(enum state state, char c) {
    int digit = isdigit((unsigned char)c);
    switch (state) {
    case START:
        return digit ? WHOLE : c == '-' ? SIGN : BROKEN;
    case SIGN:
        return digit ? WHOLE : BROKEN;
    case WHOLE:
        return digit ? WHOLE : c == '.' ? POINT : BROKEN;
    case POINT:
    case FRACTION:
        return digit ? FRACTION : BROKEN;
    case BROKEN:
        return BROKEN;
    }
    return BROKEN;
}

int is_price(const char *text) {
    enum state state = START;
    for (const char *p = text; *p != '\0'; p++) {
        state = next(state, *p);
    }
    return state == WHOLE || state == FRACTION;
}

int main(void) {
    const char *texts[] = {"12", "-3.5", "0.75", ".5", "12.", "-", "1.2.3",
        ""};
    for (int i = 0; i < 8; i++) {
        printf("'%s' %s\n", texts[i], is_price(texts[i]) ? "yes" : "no");
    }
    return 0;
}
```

```output
'12' yes
'-3.5' yes
'0.75' yes
'.5' no
'12.' no
'-' no
'1.2.3' no
'' no
```

Read a chain of `?` and `:` from the left, like `else if`. In START: a digit? Then WHOLE. Otherwise, a minus? Then SIGN.
Otherwise BROKEN.

You know `isdigit` and its cast from the lesson on text. The cast is not decoration. A `char` can be negative, for
example in a text with an `é`, and these functions are undefined for negative numbers.

## Doing something on the way

Most machines should do more than say yes or no. Where does that work go? Onto the arrows of the drawing. A word was
counted when the machine went from OUTSIDE to IN_WORD, and at no other moment. So keep the old state until you have the
new one, and look at both:

```c
enum state before = state;
state = next(before, c);
if (before == WHOLE && state == POINT) {
    // the digits before the point are complete
}
```

`next` stays as plain as the table, and the work is in one place. You will need both in the exercise.

## When the whole text is there

Suppose a cook types `3 eggs, 200 flour`. The rest of the program does not want to deal with characters and spaces. It
wants the pieces: the number 3, the word `eggs`, a comma, the number 200, the word `flour`. Such a piece is called a
**token**, and the part that makes them is a **tokenizer**. Every compiler begins with one.

A token has a kind, and some kinds carry a value. Look for the states while you read:

```c run
#include <ctype.h>
#include <stdio.h>

enum kind { NUMBER, WORD, COMMA, END, UNKNOWN };

struct token {
    enum kind kind;
    int value;           // of a NUMBER
    const char *start;   // where it begins in the text
    int length;
};

// Reads the token at *p and moves *p behind it.
struct token next_token(const char **p) {
    while (**p == ' ') {
        (*p)++;
    }
    struct token t = {.kind = UNKNOWN, .start = *p};
    if (**p == '\0') {
        t.kind = END;
        return t;
    }
    if (isdigit((unsigned char)**p)) {
        t.kind = NUMBER;
        while (isdigit((unsigned char)**p)) {
            t.value = t.value * 10 + (**p - '0');
            (*p)++;
        }
    } else if (isalpha((unsigned char)**p)) {
        t.kind = WORD;
        while (isalpha((unsigned char)**p)) {
            (*p)++;
        }
    } else {
        if (**p == ',') {
            t.kind = COMMA;
        }
        (*p)++;
    }
    t.length = *p - t.start;
    return t;
}

int main(void) {
    const char *p = "3 eggs,200 flour";
    for (struct token t = next_token(&p); t.kind != END;
            t = next_token(&p)) {
        if (t.kind == NUMBER) {
            printf("number %d\n", t.value);
        } else {
            printf("'%.*s'\n", t.length, t.start);
        }
    }
    return 0;
}
```

```output
number 3
'eggs'
','
number 200
'flour'
```

Where are the states? They are in the position in the code. While the second `while` runs, the machine is in the state
"in a number". An `enum` is right when characters arrive one at a time and you have to be able to stop anywhere. When
the whole text is in memory, loops like these are easier to read. The idea is the same.

Some details:

- `p` is a pointer to a pointer. `next_token` has to move the pointer of its caller, and for that it needs its address.
  `**p` is the character, `(*p)++` moves on.
- `**p - '0'` turns the character `'7'` into the number 7, because the digits stand next to each other in the character
  table. `value * 10 + digit` builds the number from left to right.
- The characters of a word are not copied. The token says where they begin and how many there are, and `%.*s` prints a
  string of that length.

There is one more rule hidden in the loops: **take as much as you can**. `200` is one number, not three. Every
programming language reads this way. That is why `a+++b` in C means `a++ + b`.

## When something does not belong

The machine has to have an answer for every character, also for `#`. Here it becomes an `UNKNOWN` token. Whoever gets it
can report it, and because the token knows its place, the message can say where. Do not skip strange characters
silently. The user would get a wrong result instead of an explanation.

And a machine must always move forward. Each turn of the loop has to use up at least one character or end. If you forget
the `(*p)++` in one branch, the program stays at the same place for ever. That is a common bug in tokenizers.

## Remember

- State: the few things about the past that matter now. Give each a name.
- Draw the table first: every state, every kind of character, and the end of the text.
- A tokenizer turns characters into pieces with a kind, a value and a place.
- Take as much as fits, and use up at least one character each time.
- `isdigit((unsigned char)c)`, always with the cast.
