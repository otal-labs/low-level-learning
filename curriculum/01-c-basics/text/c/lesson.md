# Text

You can keep numbers in variables. What about a name, or a line that somebody types? C has no special type for text. It
uses what you already have: an array of `char`, one box for each character. A text in C is called a **string**.

```c run
#include <stdio.h>

int main(void) {
    char name[] = "Mira";
    printf("Hello %s\n", name);
    printf("First letter: %c\n", name[0]);
    name[0] = 'K';
    printf("Hello %s\n", name);
    return 0;
}
```

```output
Hello Mira
First letter: M
Hello Kira
```

`%s` is the gap for a string, `%c` for a single character. With `name[]` you leave it to the compiler to count the
boxes. How many did it make? Most people say four.

## The zero at the end

```c run
#include <stdio.h>
#include <string.h>

int main(void) {
    char name[] = "Mira";
    printf("boxes:  %zu\n", sizeof name);
    printf("length: %zu\n", strlen(name));
    return 0;
}
```

```output
boxes:  5
length: 4
```

There are five boxes, because every string ends with one extra character that you do not see:

```memory
{"areas": [
  {"name": "`name`", "array": ["'M'", "'i'", "'r'", "'a'", "'\\0'"]}
]}
```

`'\0'` is the character with the number 0, the **terminating zero**. Remember that an array does not know how long it
is. `printf` gets the place where the text begins and walks along, printing, until it meets the zero. That is the whole
agreement about strings in C: they go up to the zero.

`strlen`, from `<string.h>`, counts the characters in front of it. It has to walk to the end each time. `sizeof` tells
how many bytes a variable takes. Both give a size, a kind of whole number that is never negative, and its gap is `%zu`.

So a word of n letters needs n + 1 boxes. What if you forget the one?

```c crash
#include <stdio.h>

int main(void) {
    char word[3] = {'h', 'e', 'y'};
    printf("%s\n", word);
    return 0;
}
```

```
ERROR: AddressSanitizer: stack-buffer-overflow on address 0x7a15ea700023
READ of size 4 at 0x7a15ea700023 thread T0
    #1 0x5aa674f8d2e7 in main main.c:5
    [32, 35) 'word' (line 4) <== Memory access at offset 35 overflows this variable
```

The addresses are different on your computer, and I left some lines out. Read what remains. Somebody **read** too far.
It happened in `main`, in `main.c`, line 5. The variable that was overrun is `word`, from line 4. `printf` printed h, e,
y, found no zero, and walked on.

## Walking through a string

You do not need the length for this. Go on until you meet the zero:

```c run
#include <ctype.h>
#include <stdio.h>

int main(void) {
    char title[] = "Room 101";
    int digits = 0;
    for (int i = 0; title[i] != '\0'; i++) {
        if (isdigit((unsigned char)title[i])) {
            digits++;
        }
        title[i] = (char)toupper((unsigned char)title[i]);
    }
    printf("%s has %d digits\n", title, digits);
    return 0;
}
```

```output
ROOM 101 has 3 digits
```

`<ctype.h>` has small functions about single characters: `isdigit`, `isalpha` for letters, `isalnum` for either,
`isspace`, `toupper`, `tolower`. They want to be given an `unsigned char`, which is a `char` that is never negative. The
cast looks clumsy, and it keeps you safe with characters like é.

A `char` is really a small number, and a table called ASCII says which number stands for which character: `'A'` is 65,
`'B'` 66, `'0'` is 48. So you can calculate: `'A' + 2` is `'C'`, and `'7' - '0'` is the number 7. Letters outside
English, like é or ß, take two or more boxes each.

## Reading a line

`scanf("%s", ...)` stops at the first space, and it does not know how big your array is. For a whole line use `fgets`:

```c run
#include <stdio.h>
#include <string.h>

int main(void) {
    char city[50];
    printf("City: ");
    if (fgets(city, sizeof city, stdin) == NULL) {
        return 1;
    }
    city[strcspn(city, "\n")] = '\0';
    printf("[%s]\n", city);
    return 0;
}
```

```input
Cape Town
```

```output
City: [Cape Town]
```

`fgets` gets the array, its size, and where to read from. `stdin` is the keyboard. It never writes more than the size
you gave, zero included, so a long line cannot overrun the array. If there is nothing left to read, it returns `NULL`, a
value that means "no string here". Always check for it.

There is one annoyance: `fgets` keeps the end of the line, so `city` holds `Cape Town\n`. The line after the `if` removes it.
`strcspn(city, "\n")` counts the characters before the first `\n`. That is the index of the `\n`, and we put a zero
there. The text now ends earlier. You will see this line everywhere.

## Comparing

This does not do what it says:

```c
if (city == "Cape Town")
```

```
warning: comparison with string literal results in unspecified behavior
```

`==` compares two places in memory, not the letters stored there, and your array is never at the same place as the text
in the code. `strcmp` compares letter by letter. Its answer is surprising: **0 means equal**. A negative number means
that the first comes earlier in the alphabet, a positive one that it comes later. All capitals come before all small
letters, because their numbers are smaller.

```c run
#include <stdio.h>
#include <string.h>

int main(void) {
    char answer[] = "yes";
    if (strcmp(answer, "yes") == 0) {
        printf("Agreed\n");
    }
    if (strcmp("apple", "pear") < 0) {
        printf("apple comes first\n");
    }
    return 0;
}
```

```output
Agreed
apple comes first
```

Write the `== 0`. `if (strcmp(a, b))` looks like "if they are the same" and is true when they are different.

## Copying and joining

A string is an array, so `=` works only in the declaration. Later, use `snprintf`. It works like `printf`, but it writes
into an array and stops at the size you give:

```c run
#include <stdio.h>

int main(void) {
    char city[] = "Cape Town";
    char label[20];
    snprintf(label, sizeof label, "%s (%d)", city, 7);
    printf("%s\n", label);
    return 0;
}
```

```output
Cape Town (7)
```

You will also meet `strcpy` and `strcat`. They write as long as there are letters and never ask how big the target is.

## Remember

- A string is an array of `char` that ends with `'\0'`. It needs one box more than it has letters.
- `strlen` counts the letters. Walk with `s[i] != '\0'`.
- `fgets(line, sizeof line, stdin)` reads a line and returns `NULL` when there is none. Cut off the `\n`.
- `strcmp(a, b) == 0` means equal. `==` does not compare text.
- `snprintf` builds text without running over.
