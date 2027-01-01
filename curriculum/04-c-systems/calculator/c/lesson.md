# A calculator

`2 + 3 * 4` is 14. If you walk from left to right and calculate as you go, you get 20. The order in which things are
written is not the order in which they are done, and parentheses can put anything inside anything. How does a program
find out what belongs together? The answer is short, and every compiler you will ever use contains it.

This is the project of the stage. The lesson gives you the idea and a small version that works. Then you build the
whole.

## Describe the language first

Look at an expression from far away. `2 + 3 * 4 + 5` is a row of pieces with plus signs between them: `2`, then `3 * 4`,
then `5`. Each piece is again a row, of smaller pieces with `*` between them. And a smallest piece is a number, or
anything at all in parentheses.

You can write that down as rules, a **grammar**:

```
expression  =  term, then any number of times:  "+" or "-", term
term        =  factor, then any number of times:  "*" or "/", factor
factor      =  number,  or  "(" expression ")",  or  "-" factor
```

There is nothing here about which operator is "stronger". It is in the structure. A term is collected completely before
the expression gets to add it. So `3 * 4` is finished before the `+` sees it.

## One function for each rule

Now translate, rule by rule. Each function reads its piece from the text, moves the position forward, and returns the
value of what it has read. This small version knows single digits, `+` and `*`, and no spaces.

```c run
#include <stdio.h>

struct parser {
    const char *p;    // the next character
};

int factor(struct parser *in) {
    int value = *in->p - '0';
    in->p++;
    return value;
}

int term(struct parser *in) {
    int value = factor(in);
    while (*in->p == '*') {
        in->p++;
        value *= factor(in);
    }
    return value;
}

int expression(struct parser *in) {
    int value = term(in);
    while (*in->p == '+') {
        in->p++;
        value += term(in);
    }
    return value;
}

int main(void) {
    struct parser in = {"2+3*4+5"};
    printf("%d\n", expression(&in));
    return 0;
}
```

```output
19
```

Follow it once with your finger on the text.

```
2+3*4+5
^            expression calls term, term calls factor: 2. No '*': 2 goes back
 ^           expression sees '+' and calls term again
  ^          term calls factor: 3
   ^         term sees '*', calls factor: 4, has 12. No '*': it gives 12
     ^       expression has 14, sees '+', calls term: 5
       ^     the end. 19
```

This way of reading is called **recursive descent**. It needs no table and no library, and the code looks like the
grammar. That is its strength: if you want to know whether the program is right, compare the two.

## Left is not right

There is a trap in the word "then". You might think of the rule like this: an expression is a term, or a term, a minus
sign and an **expression**. It describes the same texts, and the code is shorter. What does it say for `9-3-2`?

```c run
#include <stdio.h>

int digit(const char **p) {
    int value = **p - '0';
    (*p)++;
    return value;
}

int by_recursion(const char **p) {
    int value = digit(p);
    if (**p == '-') {
        (*p)++;
        return value - by_recursion(p);
    }
    return value;
}

int by_loop(const char **p) {
    int value = digit(p);
    while (**p == '-') {
        (*p)++;
        value -= digit(p);
    }
    return value;
}

int main(void) {
    const char *a = "9-3-2";
    const char *b = "9-3-2";
    printf("%d %d\n", by_recursion(&a), by_loop(&b));
    return 0;
}
```

```output
8 4
```

The first one calculated `9 - (3 - 2)`. The loop takes them from the left, `(9 - 3) - 2`, as everybody does on paper.
With `+` you would never have noticed. Test with the operators where the order matters: `-` and `/`.

## Something inside itself

The third rule is where recursion comes in. When `factor` meets a `(`, it calls `expression`, and that is the function
from which it was called itself. When the inner expression returns, a `)` must follow.

```
(1+2)*3

expression ─ term ─ factor  sees '('
                       └─ expression ─ term ─ factor: 1, '+', ... returns 3
                    factor  takes ')' and returns 3
             term   sees '*' ...
```

You need no counting of open parentheses. The call stack remembers how deep you are, and what is to be done with each
result.

In C, a function has to be declared before it is called, and here they call each other in a circle. So put the
declaration `int expression(struct parser *in);` at the top.

The minus sign in front of a number is in the same rule: `-` and then a factor. `-(2+3)` works, `2*-3` works, and `--5`
is 5.

One caution: each `(` costs a few frames on the stack. A line with a hundred thousand of them would end the program with
a stack overflow. In this project, lines are short. A program that reads files from strangers needs a limit for the
depth.

## Being wrong at the right place

The small version believes everything. Type `2+x`, and it calculates with the character `x`. What should a good one do?

- Notice the first place where something does not fit, and remember it.
- Return from all the functions without doing more damage.
- Report the place.

A parser that finds an error is deep inside a pile of calls. A simple method is to keep the error in the `struct
parser`. The first error is stored, and later ones are ignored, because they are often only results of the first:

```c
static void fail(struct parser *in, const char *reason) {
    if (in->error == NULL) {
        in->error = reason;
        in->error_at = in->p;
    }
}
```

`factor` calls `fail` when it sees neither a digit nor `(` nor `-`, and returns 0. The loops in `term` and `expression`
end by themselves, because what follows is no operator. At the very end, `main` looks at `in.error` before it believes
the value.

Two errors are easy to miss. After `2 3`, `expression` has read `2` and returns happily. So the caller must check that
nothing is **left over**. And a division by zero is no error of the grammar, but it would end your program. It has to be
checked before you divide.

## How to build it

Do not write all of it and then run it for the first time. Go in steps that each work:

1. Numbers with several digits, and spaces. `12` gives 12.
2. The loop for `+` and `-`. Try `9 - 3 - 2`.
3. `term`, with `*` and `/`. Try `2 + 3 * 4` and `100 / 5 / 2`.
4. Parentheses, then the minus sign in front. Try `-(2 + 3) * 2`.
5. Errors: something strange, something missing, something left over, a division by zero.

After each step, run the old examples too. Step 4 often breaks step 2.

You can put the tokenizer from the last lesson under this, and let the parser look at tokens. For a language with names
and strings you would want that. For five operators, a function that skips spaces is enough. Decide for yourself.

## Where this leads

Your functions calculate while they read. If they built a tree instead, with a node for each operator, you could look at
the expression later, simplify it, or translate it into instructions for a processor. That is a compiler. If this
project makes you curious, *Crafting Interpreters* from the optional tracks continues exactly here.

## Remember

- Write the grammar first. Each rule becomes a function.
- What binds more strongly is deeper in the grammar.
- Loops for `-` and `/`, so that they are worked out from the left.
- Parentheses are a call to the rule at the top.
- Keep the first error and its place. Check what is left over at the end.
