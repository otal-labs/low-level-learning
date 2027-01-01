# Text

You can keep numbers in variables. What about a name, or a line that somebody types? The type for text is `std::string`.
It behaves like a vector of characters that also knows about words.

```cpp run
#include <iostream>
#include <string>

int main() {
    std::string name = "Mira";
    std::cout << "Hello " << name << "\n";
    std::cout << "Letters: " << name.size() << "\n";
    name[0] = 'K';
    name += " Lund";
    std::cout << "Hello " << name << "\n";
}
```

```output
Hello Mira
Letters: 4
Hello Kira Lund
```

What you know about vectors still holds. The indexes begin at 0, `size()` counts, `push_back` adds one character,
`empty()` asks whether there is anything, and `[]` gives you one box. In this app an index above `size()` stops the
program. New is that `+=` adds a whole piece of text at the end. The string grows as needed.

## Joining

`+` makes a new string out of two. What is wrong here?

```cpp fails
#include <iostream>
#include <string>

int main() {
    std::string name = "Mira";
    std::string line = "Dear " + "Dr " + name;
    std::cout << line << "\n";
}
```

```
main.cpp:6:32: error: invalid operands of types 'const char [6]' and 'const char [4]' to binary 'operator+'
```

Text in quotes is not a `std::string`. It is an older thing from C: an array of characters, and the message even tells
you how long the two are. (`"Dear "` has five characters. The sixth is a zero that marks the end.) Arrays cannot be
added. `+` works as soon as one of its two sides is a real string. So `"Dear " + name` is fine, and
`"Dear " + std::string("Dr ") + name` as well.

A number does not join in either. Turn it into text with `std::to_string(7)`, or let `std::format` do the whole job:

```cpp run
#include <format>
#include <iostream>
#include <string>

int main() {
    const std::string name = "Mira";
    const std::string line = std::format("Dear {}, you are number {}",
        name, 7);
    std::cout << line << "\n";
}
```

```output
Dear Mira, you are number 7
```

## Reading words and lines

`>>` reads one word. It skips spaces first and stops at the next one. For a name like Cape Town that is not enough:

```cpp run
#include <iostream>
#include <string>

int main() {
    std::string word;
    std::string rest;
    std::cin >> word;
    std::getline(std::cin, rest);
    std::cout << "[" << word << "] [" << rest << "]\n";
}
```

```input
Cape Town
```

```output
[Cape] [ Town]
```

`std::getline` reads everything up to the end of the line. It takes the line end out of the input and does not give it
to you. Here it found what `>>` had left behind, with the space in front.

This is also the source of a famous surprise. Read a number with `>>` and then a line with `getline`, and the line is
empty. The Enter after the number was still waiting, and `getline` found an empty rest in front of it. The cure is to
skip spaces and line ends first: `std::getline(std::cin >> std::ws, line)`.

Like `>>`, `getline` counts as true while it works. So a loop over all lines of the input is
`while (std::getline(std::cin, line))`.

## Comparing

`==` compares the letters, as you would hope. `<` asks which comes first in the alphabet.

```cpp run
#include <iostream>
#include <string>

int main() {
    const std::string answer = "yes";
    const std::string first = "apple";
    const std::string second = "Pear";
    std::cout << (answer == "yes") << (first < second) << "\n";
}
```

```output
10
```

The first answer is 1, for true. The second is 0: `apple` does not come before `Pear`? A `char` is really a small
number, and a table called ASCII says which number stands for which character. `'A'` is 65, `'P'` is 80, `'a'` is 97.
All capitals come before all small letters. If that is not what you want, turn both into small letters before comparing.

Because characters are numbers, you can calculate: `'7' - '0'` is the number 7. Letters outside English, like é or ß,
take two or more boxes each, so `size()` counts them more than once.

## Letter by letter

```cpp run
#include <cctype>
#include <iostream>
#include <string>

int main() {
    const std::string title = "Room 101";
    std::string loud;
    int digits = 0;
    for (unsigned char c : title) {
        if (std::isdigit(c)) {
            ++digits;
        }
        loud += static_cast<char>(std::toupper(c));
    }
    std::cout << loud << " has " << digits << " digits\n";
}
```

```output
ROOM 101 has 3 digits
```

`<cctype>` has small functions about single characters: `std::isdigit`, `std::isalpha` for letters, `std::isalnum` for
either, `std::isspace`, `std::toupper`, `std::tolower`. They are old. They want a character that is never negative,
which is why `c` is an `unsigned char` here, and they hand back an `int`, so you cast it to `char`. Without the cast,
some places would get the number 82 instead of the letter R.

Building a new string beside the old one, as `loud` here, is usually clearer than changing a string while you walk
through it.

## Finding and cutting

```cpp run
#include <iostream>
#include <string>

int main() {
    const std::string file = "holiday.photo.png";
    const std::size_t dot = file.rfind('.');
    if (dot != std::string::npos) {
        std::cout << file.substr(0, dot) << " | " << file.substr(dot + 1)
                  << "\n";
    }
    std::cout << file.find('.') << "\n";
}
```

```output
holiday.photo | png
7
```

`find` gives the index of the first match, `rfind` of the last. If there is none, they return `std::string::npos`, which
means "no position". It is a very large number and not -1, so compare with the name. `substr(start, count)` cuts out a
piece. Without the count it goes to the end.

## Remember

- `std::string` grows by itself. `+=` adds, `size()` counts, `==` compares the letters.
- Text in quotes is not yet a string. One side of `+` has to be one.
- `>>` reads a word, `std::getline(std::cin, line)` a whole line.
- `find` returns `std::string::npos` when there is nothing.
- Capitals and small letters are different characters, and all capitals come first.
