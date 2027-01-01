# Bits

A file on a Linux system has permissions: the owner may read it, write it, run it. Three answers, each yes or no. You
could keep three `int`s for that, twelve bytes. The system keeps three **bits** in one number, and you have seen the
result if you ever typed `chmod 644`. Hardware, file formats and network packets are full of numbers like this. To read
them, you have to look inside a number.

## Counting with two digits

A bit is the smallest piece of information, 0 or 1. A byte is eight bits. Ten fingers gave us ten digits, and each place
in a decimal number is worth ten times the one to its right. With only two digits, each place is worth twice the one to
its right:

```memory
{"title": "one byte, with what each place is worth", "areas": [
  {"row": true, "cells": [
    {"label": "128", "value": "0"}, {"label": "64", "value": "0"}, {"label": "32", "value": "1"}, {"label": "16", "value": "0"},
    {"label": "8", "value": "1"}, {"label": "4", "value": "1"}, {"label": "2", "value": "0"}, {"label": "1", "value": "1"}], "note": "32 + 8 + 4 + 1 = 45"}
]}
```

That is the **binary** way to write 45. All eight bits set make 255, and that is why a byte ends there. Bits are
numbered from the right, beginning with 0. Bit 3 has the value 8.

Long rows of zeros and ones are hard to read. So people group four bits into one digit. Four bits can be 0 to 15, and
the digits after 9 are the letters a to f. This is **hexadecimal**, base 16:

```
0010 1101
   2    d      0x2d = 2 * 16 + 13 = 45
```

In C, `0x2d` is just another way to write 45. The value is the same, and so is the memory. `0b101101` works too, in GCC
and in the newest C standard.

```c run
#include <stdio.h>

int main(void) {
    int a = 45;
    int b = 0x2d;
    printf("%d %d\n", a, b);
    printf("%x %02x %08x\n", a, 10, 255);
    return 0;
}
```

```output
45 45
2d 0a 000000ff
```

`%x` prints a number in hexadecimal. `%02x` fills up with zeros to two digits, which is what you want for a byte.

## Moving bits

`x << n` moves all bits `n` places to the left, and zeros come in from the right. Each place doubles the value. `x >> n`
moves them to the right, and what falls off is gone.

The most useful number of this kind is `1u << n`: a single 1, at place `n`. The `u` makes the 1 unsigned. For work with
bits, use unsigned types. In a signed number, the highest bit means something else, and the next lesson shows how much
trouble that makes.

## Combining bits

Four operators look at two numbers, bit by bit.

```
  a   0011        0011        0011
  b   0101        0101        0101
  &   0001    |   0111    ^   0110
```

- `a & b` has a 1 where **both** have one.
- `a | b` has a 1 where **at least one** has one.
- `a ^ b` has a 1 where they **differ**.
- `~a` turns every bit around.

Do not mix them up with `&&` and `||`. Those take whole numbers as true or false. `6 && 1` is 1, because both are not
zero. `6 & 1` is 0, because 110 and 001 share no bit.

## Switches

With a single 1 at the right place, called a **mask**, these operators do four jobs. Predict each line before you run
it.

```c run
#include <stdio.h>

void print_bits(unsigned value) {
    for (int bit = 7; bit >= 0; bit--) {
        putchar(value & (1u << bit) ? '1' : '0');
    }
    putchar('\n');
}

int main(void) {
    unsigned lamps = 0;
    lamps = lamps | (1u << 5);     // switch lamp 5 on
    lamps |= 1u << 1;              // the same for lamp 1, in short form
    print_bits(lamps);
    lamps ^= 1u << 0;              // turn lamp 0 around
    print_bits(lamps);
    lamps &= ~(1u << 5);           // switch lamp 5 off
    print_bits(lamps);
    if (lamps & (1u << 1)) {       // is lamp 1 on?
        printf("lamp 1 is on\n");
    }
    return 0;
}
```

```output
00100010
00100011
00000011
lamp 1 is on
```

Switching off needs the most thought. `1u << 5` is `00100000`. `~` turns it into `11011111`: all ones, except for bit 5.
With that, `&` keeps every other bit and clears this one.

`value & (1u << bit)` is not 1 when the bit is set. For bit 5 it is 32. In an `if` that is fine, since everything but 0
is true. Comparing it with 1 is a mistake that works for bit 0 only.

## Give the bits names

`1u << 5` tells the reader nothing. In real code each switch has a name, and a set of them travels as one number:

```c run
#include <stdio.h>

enum {
    CAN_READ = 1 << 0,
    CAN_WRITE = 1 << 1,
    CAN_SHARE = 1 << 2,
};

void describe(unsigned rights) {
    if (rights & CAN_READ) {
        printf("read ");
    }
    if (rights & CAN_WRITE) {
        printf("write ");
    }
    if (rights & CAN_SHARE) {
        printf("share ");
    }
    printf("(%u)\n", rights);
}

int main(void) {
    describe(CAN_READ | CAN_SHARE);
    unsigned rights = CAN_READ | CAN_WRITE;
    if ((rights & CAN_WRITE) == CAN_WRITE) {
        rights &= ~CAN_WRITE;
    }
    describe(rights);
    return 0;
}
```

```output
read share (5)
read (1)
```

These numbers are called **flags**. An `enum` may choose its numbers itself, and it needs no name if you only want the
constants. Give flags the values 1, 2, 4, 8 and so on, so that no two share a bit. When you open a file in the stage
about operating systems, you will write `O_WRONLY | O_CREAT`, and now you know what that is.

Look at the parentheses in `(rights & CAN_WRITE) == CAN_WRITE`. They are needed. In C, `==` comes before `&`, which was
decided long ago and regretted since. The compiler helps:

```c crash
#include <assert.h>

int main(void) {
    unsigned rights = 2;
    assert(rights & 2 == 2);
    return 0;
}
```

```
main.c:5:19: warning: suggest parentheses around comparison in operand of '&' [-Wparentheses]
app: main.c:5: main: Assertion `rights & 2 == 2' failed.
```

Without the parentheses it is `rights & (2 == 2)`, which is `rights & 1`, which is 0. Always write them.

## Several bits as one small number

A mask can have more than one bit. A color on a screen is often one number with a byte for each of red, green and blue.
To get one of them, move it to the right end, then cut off the rest:

```c run
#include <stdio.h>

int main(void) {
    unsigned color = 0xff8c1a;
    unsigned red = (color >> 16) & 0xff;
    unsigned green = (color >> 8) & 0xff;
    unsigned blue = color & 0xff;
    printf("%u %u %u\n", red, green, blue);
    unsigned swapped = blue << 16 | green << 8 | red;
    printf("%06x\n", swapped);
    return 0;
}
```

```output
255 140 26
1a8cff
```

`0xff` is eight ones. In hexadecimal you can see the three bytes in the number without any calculation: `ff`, `8c`,
`1a`. That is why people who work with bits write numbers this way.

## A shift that goes too far

An `unsigned` has 32 bits. Moving it by 32 or more places is not "everything falls out". It is undefined, and so is a
negative distance.

```c crash
#include <stdio.h>

int main(void) {
    int places = 32;
    unsigned all = 1u << places;
    printf("%u\n", all);
    return 0;
}
```

```
main.c:5:23: runtime error: shift exponent 32 is too large for 32-bit type 'unsigned int'
```

If the distance comes from the input, check it first.

## Remember

- Bit `n` has the value `1u << n`. One hexadecimal digit is four bits.
- On: `x |= mask`. Off: `x &= ~mask`. Around: `x ^= mask`. Test: `x & mask`.
- Flags are named masks, combined with `|`.
- Put parentheses around `(x & mask)` when you compare it.
- Use unsigned types, and never shift by 32 or more in a 32-bit number.
