# Project: a grade book

You know all the parts now: variables, conditions, loops, functions, vectors, text and structs. Each lesson so far gave
you a program with one hole in it. This time there is no frame. The hard question is a new one: where do you begin?

We will build a program for a small café together, step by step. Then you build a grade book in the same way.

## Begin with the output

Write down exactly what you want to see, for a small input. Do it on paper, before any code. The café types the name of
a drink, its price, and how many were sold on Friday, Saturday and Sunday. It wants a table with the earnings of each
drink, and the best seller at the end:

```
Espresso 2.20 40 55 31       Espresso     277.20
Cocoa 3.50 12 30 41          Cocoa        290.50
                             Best: Cocoa
```

This picture answers many questions already. What do we have to keep for a drink? The name, the price, and three
numbers. Do we have to keep all drinks, or could we print and forget? The table alone could do without, but the last
line needs the best of all.

## Then the data

Data first, functions second. If the struct is right, the functions nearly write themselves:

```cpp
struct Drink {
    std::string name;
    double price = 0;
    std::array<int, 3> sold{};
};
```

There are always three days, so this is an `std::array` and not a vector. The empty braces fill it with zeros.

## Then the list of jobs

Say in plain words what has to happen, and give each job a name:

- read all drinks
- the earnings of one drink
- print the table

Now write a program that does **almost nothing, but runs**. The functions exist and give silly answers. Such a stand-in
is called a **stub**.

```cpp run
#include <array>
#include <iostream>
#include <string>
#include <vector>

struct Drink {
    std::string name;
    double price = 0;
    std::array<int, 3> sold{};
};

std::vector<Drink> read_drinks() {
    return {{"Espresso", 2.2, {40, 55, 31}}, // stub
            {"Cocoa", 3.5, {12, 30, 41}}};
}

double earnings(const Drink& drink) {
    return drink.price; // stub: as if one had been sold
}

int main() {
    for (const Drink& drink : read_drinks()) {
        std::cout << drink.name << " " << earnings(drink) << "\n";
    }
}
```

```output
Espresso 2.2
Cocoa 3.5
```

The numbers are wrong, and that is all right. Nothing is read yet, and two drinks are written into the code. But it
compiles, it runs, and from now on you always have a program that runs. Fill in one stub, run, look, go on. If something
breaks, it is what you wrote in the last five minutes.

## Reading the records

Reading is the messiest job, so it gets its own function. It returns the finished vector, and `main` does not have to
know how it came about:

```cpp
std::vector<Drink> read_drinks() {
    std::vector<Drink> drinks;
    Drink next;
    while (std::cin >> next.name >> next.price
                    >> next.sold[0] >> next.sold[1] >> next.sold[2]) {
        drinks.push_back(next);
    }
    return drinks;
}
```

If any of the five values is missing, the condition is false, and the half-read drink never gets into the vector.
Returning a whole vector sounds expensive. It is not: C++ hands the finished one over without copying the values.

## A table that lines up

Names have different lengths, so plain gaps make a ragged table. A number in the pattern of `std::format` gives a gap
its width:

```cpp run
#include <format>
#include <iostream>

int main() {
    std::cout << std::format("[{}] [{:.2f}]\n", "Tea", 9.5);
    std::cout << std::format("[{:>8}] [{:>8.2f}]\n", "Tea", 9.5);
    std::cout << std::format("[{:<8}] [{:>8.2f}]\n", "Tea", 9.5);
    std::cout << std::format("[{:<8}] [{:>8.2f}]\n", "Cappuccino", 1204.0);
}
```

```output
[Tea] [9.50]
[     Tea] [    9.50]
[Tea     ] [    9.50]
[Cappuccino] [ 1204.00]
```

After the colon, `<` puts the value on the left and `>` on the right. Then comes the width, and then the digits after
the point. The width counts everything, the point included. If something is longer than its width, nothing is cut off,
and the line sticks out. Words go to the left and numbers to the right, so that the digits stand under each other.

The brackets are a trick for finding out where the spaces are. Take them out when it looks right.

## Put together

After the last drink, press Ctrl+D on an empty line. It ends the input, as in the lesson on loops:

```cpp run
#include <array>
#include <format>
#include <iostream>
#include <string>
#include <vector>

struct Drink {
    std::string name;
    double price = 0;
    std::array<int, 3> sold{};
};

std::vector<Drink> read_drinks() {
    std::vector<Drink> drinks;
    Drink next;
    while (std::cin >> next.name >> next.price
                    >> next.sold[0] >> next.sold[1] >> next.sold[2]) {
        drinks.push_back(next);
    }
    return drinks;
}

double earnings(const Drink& drink) {
    int cups = 0;
    for (int day : drink.sold) {
        cups += day;
    }
    return cups * drink.price;
}

Drink best_seller(const std::vector<Drink>& drinks) {
    Drink best = drinks[0];
    for (const Drink& drink : drinks) {
        if (earnings(drink) > earnings(best)) {
            best = drink;
        }
    }
    return best;
}

int main() {
    const std::vector<Drink> drinks = read_drinks();
    if (drinks.empty()) {
        std::cout << "Nothing sold\n";
        return 0;
    }
    for (const Drink& drink : drinks) {
        std::cout << std::format("{:<12}{:>7.2f}\n", drink.name,
            earnings(drink));
    }
    std::cout << std::format("Best: {}\n", best_seller(drinks).name);
}
```

```input
Espresso 2.20 40 55 31
Cocoa 3.50 12 30 41
```

```output
Espresso     277.20
Cocoa        290.50
Best: Cocoa
```

`main` reads like the list of jobs. That is what you are aiming for.

## Try to break it

A program that works for your example is half done. Now be the person who wants it to fail. What if there is nothing to
read? What if there is one drink? What if two earn the same?

`best_seller` begins with `drinks[0]`. It relies on there being one. Suppose `main` had no check for an empty list:

```cpp crash
#include <iostream>
#include <string>
#include <vector>

std::string longest(const std::vector<std::string>& names) {
    std::string best = names[0];
    for (const std::string& name : names) {
        if (name.size() > best.size()) {
            best = name;
        }
    }
    return best;
}

int main() {
    const std::vector<std::string> nobody;
    std::cout << longest(nobody) << "\n";
}
```

```
Assertion '__n < this->size()' failed.
```

Index 0 has to be less than the size, and the size is 0. Every "best of" and every average has this trap, so ask
`empty()` before you call them. An average is even more secretive. With `double` values, dividing by a count of zero
does not stop the program. It prints `nan`, short for "not a number", or `-nan`. When you see that in your output, look
for a count that is 0.

## Now yours

The task is in the exercise of this lesson. Go the same way: copy the example output onto paper, write the struct, list the jobs,
make stubs that run, then fill them in one at a time. Check after every one. Reading first, because without data you
cannot test anything else.

You will get stuck somewhere. Use the last lesson: a small case, what you expect, what you see.

## Remember

- Begin with the output, then the data, then a list of jobs with names.
- Have a program that runs from the first minutes on, and fill in one stub at a time.
- `{:<12}` for words, `{:>7.2f}` for numbers: side, width, digits after the point.
- "The best of" and "the average of" need at least one. Ask `empty()` first.
- Try nothing, one, two equal ones, and many.
