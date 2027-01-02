# Debugging with gdb

A line with `std::cout` answers one question. For the next one you change the program, compile, and run again. In a
large C++ project that takes minutes each time. A **debugger** turns this round. It stops the program in the middle of
its work, and then you ask as many questions as you like.

You need a terminal for this lesson, and gdb: `sudo apt install gdb`, or on Arch `sudo pacman -S gdb`. Do not only read the sessions, type them. Save
this as `songs.cpp`. It looks for the longest song and then prints the list. Predict the output.

<!-- mac: gdb does not run on the newer ones with a processor of Apple's. Read the sessions to see how a debugger is used, and type those of the next lesson, "Debugging with lldb". -->
<!-- windows: the terminal of the app has lldb and no gdb. Read the sessions to see how a debugger is used, and type those of the next lesson, "Debugging with lldb". -->

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Song {
    std::string title;
    int seconds;
};

int to_seconds(const std::string& length) {
    auto colon = length.find(':');
    int minutes = std::stoi(length.substr(0, colon));
    int seconds = std::stoi(length.substr(colon + 1));
    return minutes * 60 + seconds;
}

int main() {
    std::vector<Song> songs;
    songs.push_back({"Harbour", to_seconds("3:05")});
    songs.push_back({"Slow Train", to_seconds("6:40")});
    songs.push_back({"Rain", to_seconds("2:10")});

    Song& longest = songs[0];
    for (const Song& song : songs) {
        if (song.seconds > longest.seconds) {
            longest = song;
        }
    }

    std::cout << "longest: " << longest.title << "\n";
    for (const Song& song : songs) {
        std::cout << song.title << " " << song.seconds << "\n";
    }
}
```

```output
longest: Slow Train
Slow Train 400
Slow Train 400
Rain 130
```

The longest song is right. But "Harbour" has disappeared from the list. The sanitizers were on, and they said nothing.

## Start it under gdb

```
g++ -std=c++20 -g songs.cpp -o songs
gdb songs
```

`-g` puts a table into the program that says which instruction belongs to which line. Without it, gdb can only show
you functions. Leave out `-O2` while you are debugging. An optimised program no longer does things line by line.

gdb shows a prompt, `(gdb)`. Nothing runs yet. Tell it first where to stop, then start:

```
(gdb) break to_seconds
Breakpoint 1 at 0x239a: file songs.cpp, line 10.
(gdb) run
Breakpoint 1, to_seconds (length="3:05") at songs.cpp:10
10	int to_seconds(const std::string& length) {
(gdb) next
11	    auto colon = length.find(':');
(gdb) next
12	    int minutes = std::stoi(length.substr(0, colon));
(gdb) next
13	    int seconds = std::stoi(length.substr(colon + 1));
(gdb) print minutes
$1 = 3
(gdb) backtrace
#0  to_seconds (length="3:05") at songs.cpp:13
#1  0x000055555555656d in main () at songs.cpp:19
```

(If gdb asks about "debuginfod", answer `n`.) A **breakpoint** is a place where the program stops: a function, or a
line like `break 24`. gdb always shows the line that comes next. **It has not run yet.** That confuses everybody once.

- `next` runs one line, with everything that it calls.
- `step` goes into the function that the line calls.
- `finish` runs to the end of the function you are in, and shows what it returned.
- `continue` runs on to the next breakpoint.
- `print` shows any expression, also a whole string or vector.
- `backtrace` says how the program got here: line 19 of `main` called this function.

In C++, `step` often lands inside the library, because a string is created on the way. `finish` gets you out again. Or
tell gdb once that you are not interested in the library:

```
(gdb) skip -gfi /usr/include/c++/*/*
(gdb) skip -gfi /usr/include/c++/*/*/*
```

## Who changed this?

Back to the lost song. You know only this: the list is right before the loop, and wrong at the end. You could walk
through the loop. In a real program you cannot, because a hundred places could have changed it. For that there is the
**watchpoint**. Leave gdb with `quit`, start it again and stop before the loop:

```
(gdb) break 24
(gdb) run
24	    for (const Song& song : songs) {
(gdb) print songs
$1 = std::vector of length 3, capacity 4 = {{title = "Harbour", seconds = 185}, {title = "Slow Train", seconds = 400}, {title = "Rain", seconds = 130}}
(gdb) watch -l songs[0].seconds
Hardware watchpoint 2: -location songs[0].seconds
(gdb) continue

Hardware watchpoint 2: -location songs[0].seconds

Old value = 185
New value = 400
0x0000555555556e91 in Song::operator= (this=0x55555556f340) at songs.cpp:5
(gdb) backtrace
#0  0x0000555555556e91 in Song::operator= (this=0x55555556f340) at songs.cpp:5
#1  0x000055555555677f in main () at songs.cpp:26
(gdb) frame 1
26	            longest = song;
```

You said "stop when this changes", and the processor itself kept watch. `-l` means: work out the address now, and
watch that place. The write happened in `Song::operator=`, the assignment that the compiler made for you, and it was
called by line 26.

So `longest = song` writes into the list. Why? Ask where the two live:

```
(gdb) print &longest
$2 = (Song *) 0x55555556f340
(gdb) print &songs[0]
$3 = (Song *) 0x55555556f340
```

The same address. `longest` is a reference, another name for `songs[0]`. A reference cannot be made to refer to
something else later. An assignment to it always writes to the thing behind it. What was meant is an index, or a
pointer that moves:

```cpp
const Song* longest = &songs[0];
...
longest = &song;
```

A little `const` would have told you before: with `const Song& longest`, line 26 does not compile.

This is the tool that printing cannot replace. To print, you have to know already where to look.

## Only the interesting time

A loop runs ten thousand times and goes wrong in round 7 312. Give the breakpoint a condition, again in a new gdb:

```
(gdb) break 25 if song.seconds > 300
(gdb) run
Breakpoint 1, main () at songs.cpp:25
25	        if (song.seconds > longest.seconds) {
(gdb) print song
$1 = (const Song &) @0x55555556f368: {title = "Slow Train", seconds = 400}
```

## An exception nobody caught

Somebody enters `live` instead of a length. `std::stoi` cannot read it and throws an **exception**. When nobody
catches it, the program is stopped:

```cpp crash
#include <iostream>
#include <string>

int to_seconds(const std::string& length) {
    auto colon = length.find(':');
    int minutes = std::stoi(length.substr(0, colon));
    int seconds = std::stoi(length.substr(colon + 1));
    return minutes * 60 + seconds;
}

int main() {
    std::cout << to_seconds("6:40") << "\n";
    std::cout << to_seconds("live") << "\n";
}
```

```
terminate called after throwing an instance of 'std::invalid_argument'
  what():  stoi
```

No line, no value. Save it as `live.cpp`, build it with `-g`, and ask gdb to stop at the moment of the `throw`:

```
(gdb) catch throw
Catchpoint 1 (throw)
(gdb) run
Catchpoint 1 (exception thrown), 0x00007ffff7cbb35a in __cxa_throw () from …/libstdc++.so.6
(gdb) backtrace
#0  0x00007ffff7cbb35a in __cxa_throw () from …/libstdc++.so.6
#1  0x00007ffff7ca9277 in std::__throw_invalid_argument(char const*) () from …/libstdc++.so.6
#2  0x0000555555556ada in __gnu_cxx::__stoa<long, int, char, int> (…)
#3  0x00005555555567ee in std::__cxx11::stoi (__str="live", …)
#4  0x00005555555563d5 in to_seconds (length="live") at live.cpp:6
#5  0x0000555555556562 in main () at live.cpp:13
(gdb) frame 4
6	    int minutes = std::stoi(length.substr(0, colon));
(gdb) print length
$1 = "live"
```

Four frames belong to the library. Skip them, as you do in a sanitizer report. The first that is yours is number 4,
and there you find the text that could not be read. `frame 4` moves you to that call with its own variables. `up` and
`down` go one step.

If a wrong text is something that may happen, the program should not die of it. Catch the exception where you can do
something sensible. **Exceptions** get a lesson of their own; this is all you need today:

```cpp
try {
    return std::stoi(text);
} catch (const std::invalid_argument&) {   // from <stdexcept>
    return -1;
}
```

It is the same with a crash like a null pointer. You need no breakpoint: `run`, and gdb stops where it dies. Then walk
up through the frames, and ask at each one "is this still right?". The line that crashes is often innocent. The
mistake is further down, where the bad value came from.

## After the fact

A crashed program can leave a **core dump**, a file with all of its memory at that moment. So you can look at a crash
that happened last night, or on another machine. `ulimit -c unlimited` allows it in this terminal. Where the file goes
depends on the system. Ubuntu puts it into `/var/lib/apport/coredump`, under a long name that begins with `core.` and
has the program's name in it. Give gdb both, the program and that file: `gdb live /var/lib/apport/coredump/core.…`. On
other systems `systemd-coredump` collects them, and `coredumpctl debug live` opens the last one. `backtrace`, `frame`
and `print` work as before. `next` and `continue` do not. It is a photograph and no running program.

## Remember

- Build with `-g` and without optimisation. `break` a function or a line, then `run`.
- `next` over a call, `step` into it, `finish` out of it, `continue` to the next stop. The line you see has not run
  yet.
- `backtrace`, then `frame N` for the first frame that is yours, then `print` and `info locals`.
- `watch -l x` finds who changes x. `break 25 if x > 300` waits for the round you want.
- `catch throw` stops where an exception starts, and not where the program ends.
