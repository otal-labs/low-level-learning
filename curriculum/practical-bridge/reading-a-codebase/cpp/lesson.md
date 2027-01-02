# Reading a codebase

On your first day somebody gives you a folder with two thousand files and says: "The fares are wrong for people of 65.
Can you have a look?" You could begin with the first file and read. After a week you would have forgotten the
beginning, and not have found the fares. Nobody knows a large codebase by reading all of it. What experienced people
can do is find the forty lines that matter, and leave the rest alone.

## A project to try it on

The commands below only make sense when you can type them. So here is a small project for tram tickets, with a history of
two months and two people. You need git and make: `sudo apt install git make`, or on Arch `sudo pacman -S git make`. Copy the whole block, paste it into a
terminal in a folder of your own, and press Enter. You need not read it. It makes a folder `tram`, and leaves your own
settings of git alone.

<!-- mac: git and make came with the compiler. -->
<!-- windows: make is in the terminal of the app, and you get git from [git-scm.com](https://git-scm.com). -->

```sh
sh <<'TRAM'
set -e
mkdir tram && cd tram
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
git init -q -b main
commit() {  # who, day, message
    export GIT_AUTHOR_NAME=$1 GIT_AUTHOR_EMAIL=$1@example.com
    export GIT_AUTHOR_DATE="2026-$2T10:00:00+0000"
    export GIT_COMMITTER_NAME=$1 GIT_COMMITTER_EMAIL=$1@example.com
    export GIT_COMMITTER_DATE="$GIT_AUTHOR_DATE"
    git add -A && git commit -q -m "$3"
}
echo "Fares for the tram in the old town." > README.md
echo "/tram" > .gitignore
printf 'tram: main.cpp fare.cpp fare.h\n\tg++ -std=c++20 -Wall main.cpp fare.cpp -o tram\n' > Makefile
cat > fare.h <<'END'
// Returns the price in cents.
int fare(int zones, int age);
END
cat > fare.cpp <<'END'
#include "fare.h"

int fare(int zones, int age) {
    if (age <= 5) {
        return 0;
    }
    int price = 90 + 120 * zones;
    return price;
}
END
cat > main.cpp <<'END'
#include <iostream>
#include <string>
#include "fare.h"

int main(int argc, char* argv[]) {
    if (argc < 3) {
        return 1;
    }
    std::cout << "Please pay " << fare(std::stoi(argv[1]), std::stoi(argv[2])) << " cents\n";
}
END
commit alice 02-02 "Fares for adults and children"
perl -pi -e 's|^(?=.*return price)|    if (age >= 65) {\n        price = price / 2;\n    }\n|' fare.cpp
commit alice 02-16 "Half price from 65"
perl -pi -e 's|return price;|return (price + 4) / 5 * 5;|' fare.cpp
commit bob 02-18 "Round up to 5 cents, the machines take no smaller coins"
echo "Build it with make, then: ./tram ZONES AGE" >> README.md
commit alice 02-23 "Say how to build it"
perl -pi -e 's|^(?=.*int price)|    if (zones > 5) {\n        zones = 5;\n    }\n|' fare.cpp
commit bob 03-02 "Nobody pays for more than 5 zones"
perl -pi -e 's/age <= 5/age < 6/; s/age >= 65/age > 65/' fare.cpp
commit bob 03-12 "Tidy up the conditions"
perl -pi -e 's/^(?=        return 1;)/        std::cout << "usage: tram ZONES AGE\\n";\n/' main.cpp
commit alice 03-16 "Say how to use it when an argument is missing"
echo "Children under 6 travel free." >> README.md
commit alice 03-20 "Tell parents about the children"
TRAM
```

Then `cd tram`, and your output will be the one you see here. When git fills the window and waits, `q` leaves.

## Begin with what it does

Before any code, spend half an hour like this:

1. **Read the README**, at least the part about building.
2. **Build it and run it.** If that does not work, nothing you change can be checked. Write down what was missing. The
   next person will be grateful.
3. **Run the tests.** They tell you whether things work today, and they are examples of how the parts are used. (The
   trams have none. That happens too.)
4. **Look at the folders and the build file.** `CMakeLists.txt` or the `Makefile` says which programs and libraries
   there are and who needs whom. That is the map.

```
$ make -s
$ ./tram 2 30
Please pay 330 cents
$ ./tram 2 65
Please pay 330 cents
$ ./tram 2 66
Please pay 165 cents
```

So the complaint is right: half price begins at 66.

Then ask the history which files matter. In most projects a small number of them gets most of the changes:

```
$ git log --format= --name-only | sort | uniq -c | sort -rn | head -3
      5 fare.cpp
      3 README.md
      2 main.cpp
```

(git keeps every change as a **commit**: what changed, who did it, when, and a message. A `|` hands the output of one
command to the next, which here counts equal lines and sorts them.)

## Follow one thing

Do not try to understand the program. Follow one question through it. The best place to begin is something you can
**see**: a text on the screen, an error message, the name of an option. The fare program prints
`Please pay 330 cents`. Search for that:

```
$ git grep -n "Please pay"
main.cpp:10:    std::cout << "Please pay " << fare(std::stoi(argv[1]), std::stoi(argv[2])) << " cents\n";
```

`git grep` searches all files of the project. (`rg` does the same outside of git, and quickly.) One line of output,
and you know that the price comes from `fare`. Next question: where is that, and who else uses it?

```
$ git grep -n "fare("
fare.cpp:3:int fare(int zones, int age) {
fare.h:2:int fare(int zones, int age);
main.cpp:10:    std::cout << "Please pay " << fare(std::stoi(argv[1]), std::stoi(argv[2])) << " cents\n";
```

The definition, the promise, and one caller. In two steps you went from the screen to the right function, without
reading anything else. In an editor, "go to definition" and "find references" do the same, and they do not confuse
`fare` with `welfare`.

When the text is put together from pieces, or you cannot find the way, let the program show it. Set a breakpoint in
the function and look at the backtrace. It is the way from `main` to the place you care about, with real values.

A few habits help on the way:

- **Read the header first.** It is the table of contents of the `.cpp` file: what it offers, with comments, and
  without the how.
- **Read the members of a class before its functions.** If you know what is stored, you can guess half of the code.
- **C++ hides calls.** A `}` runs destructors, an `=` may be a function, and a virtual call can end in one of several
  classes. Search for `override` with the function's name to see all of them.
- **Believe names, and check them once.** You need not read `save_file` as long as it does what it says.
- **Take notes**: three lines, who calls whom. They are gone from your head after lunch.

## Why is it like this?

Now you are at the function, and it has a strange line. Before you repair it, find out why it is there. `git blame`
shows for each line who changed it last, and in which commit:

```
$ git blame --date=short -L 11,14 fare.cpp
857a2b11 (bob   2026-03-12 11)     if (age > 65) {
71811b5e (alice 2026-02-16 12)         price = price / 2;
71811b5e (alice 2026-02-16 13)     }
dc051c69 (bob   2026-02-18 14)     return (price + 4) / 5 * 5;
```

(`-L 11,14` asks for these lines only. The strange number in front is the name of the commit.)

The last line looks odd, and you would perhaps like to simplify it. `git show dc051c6` has the answer in its message:
*Round up to 5 cents, the machines take no smaller coins*. Good that you asked. A strange line in old code is often a
bug that somebody has already paid for once.

And line 11 is the one from the complaint. It says `>`, and a person of 65 is left out. Was that intended? Ask when
that text came or went:

```
$ git log --oneline -S "age >= 65"
857a2b1 Tidy up the conditions
71811b5 Half price from 65
```

`-S` finds the commits that added or removed a text. The first commit wanted "from 65". The later one only wanted to
tidy up, and broke it. Now you know that it is a bug, since when, and why.

(The word *blame* is unlucky. You are looking for a reason and not for a culprit.)

## Since when is it broken?

Here you could see the line. Often you cannot. You know only that it worked in January, and there are 800 commits
since. Then let git search by halving. `git bisect` takes a commit from the middle, you say whether it is good or bad,
and half of them are out of the question. Ten answers are enough for a thousand commits.

```
$ git bisect start
status: waiting for both good and bad commits
$ git bisect bad
status: waiting for good commit(s), bad commit known
$ git bisect good 71811b5
Bisecting: 2 revisions left to test after this (roughly 2 steps)
[fd8ec0e00ea1b181ec5f50ac4ee1b59f24dfe624] Nobody pays for more than 5 zones
```

`bad` means the commit you have now. The folder has changed: it holds the project as it was in the middle, on 2 March.
Build it, try `./tram 2 65`, and answer with `git bisect good` or `git bisect bad`, until one commit is left.

If a command can decide, git does it all by itself. It has to return 0 for good, and `grep -q` does so when it finds the
text. With `-B`, `make` builds everything anew. Git changes files so fast here that `make` may not notice:

```
$ git bisect run sh -c 'make -s -B && ./tram 2 65 | grep -q "Please pay 165"'
…
857a2b1176cf1ce519da9ea4f9c9c1606a59f526 is the first bad commit
commit 857a2b1176cf1ce519da9ea4f9c9c1606a59f526
Author: bob <bob@example.com>
…
    Tidy up the conditions
…
 fare.cpp | 4 ++--
```

`git bisect reset` brings you back. This is where small commits pay off. "The bug is in this change of one line" is an
answer. "It is in this change of 4000 lines" is not.

## Change it safely

The right place is found. The rest is discipline:

1. **First a test that fails**, here for an age of 65. If the project has no tests, write one for what the function
   does **today**, so that you notice when you change more than you wanted.
2. **Find everybody who is affected.** `git grep` for the name, once more.
3. **Make the smallest change** that does it, in the style of the file. If others return -1 for an error, you do too.
   If there is a helper for a message, use it. Your own taste does not matter here.
4. **Do not tidy up in the same commit.** You have just seen what comes of that. Make a second commit for it, or none.
5. **Read your own change** with `git diff` before you hand it in, as if somebody else had written it.
6. **Say why in the message.** "Fix fare" helps nobody. "Half price from 65 again, `>` left out people of exactly 65"
   is what you would have liked to find.

## Remember

- Build it and run it before you read. Then follow one question from something you can see on the screen.
- `git grep` for texts and names. Headers and class members before functions. A breakpoint and a backtrace when you
  are lost.
- `git blame` and `git show` say why. `git log -S text` says when it came or went.
- `git bisect` finds the first bad commit in about ten steps for a thousand.
- Smallest change, in the style of the place, with a test, and nothing else in the same commit.
