# Debugging with lldb

There are two debuggers you will meet. gdb comes with GCC and is at home on Linux. **lldb** belongs to Clang, and it
is the one on every Mac, in Xcode and inside many editors. What you do is the same in both: stop, look, step, ask who
changed it. Only the words differ. So this lesson takes a new bug and hunts it with lldb, and then lets the debugger
and the sanitizer work on it together.

On Arch you get it with `sudo pacman -S lldb`. On Ubuntu 24.04 you get it with `sudo apt install lldb-20`. Then type `alias lldb=lldb-20`, so that this terminal
knows the short name. (Without a number you get version 18. It crashes itself when GCC's address sanitizer reports
something, and that is half of this lesson.) If you have only gdb, follow along with the table below.

<!-- mac: lldb came with the compiler, and nothing has to be installed. -->
<!-- windows: lldb came with the app. Press **Open the terminal** above, and nothing has to be installed. -->

## Ten bolts are missing

A shop counts its stock. `find_or_add` returns a reference to the item with a name, and adds it first if it is not
there. 40 and 25 and 10 should be 75. (The program has a class. If you have not met one yet, do the lesson "Classes"
first.)

```cpp crash
#include <iostream>
#include <string>
#include <vector>

struct Item {
    std::string name;
    int count;
};

class Stock {
public:
    // Returns the item with this name. Adds it first if it is not there.
    Item& find_or_add(const std::string& name) {
        for (Item& item : items_) {
            if (item.name == name) {
                return item;
            }
        }
        items_.push_back({name, 0});
        return items_.back();
    }

    int total() const {
        int sum = 0;
        for (const Item& item : items_) {
            sum += item.count;
        }
        return sum;
    }

private:
    std::vector<Item> items_;
};

int main() {
    Stock stock;
    Item& bolts = stock.find_or_add("bolts");
    bolts.count += 40;
    Item& nuts = stock.find_or_add("nuts");
    nuts.count += 25;
    bolts.count += 10;
    std::cout << stock.total() << "\n";
}
```

Save it as `stock.cpp`. First without any sanitizer, the way a user would have it:

```
$ g++ -std=c++20 -g stock.cpp -o stock
$ ./stock
65
```

No crash and no message. Ten bolts have vanished.

## Stop and look

The last addition is in line 41 of the file. Stop there.

```
$ lldb stock
(lldb) b stock.cpp:41
Breakpoint 1: where = stock`main + 234 at stock.cpp:41:11, address = 0x00000000000023d3
(lldb) run
Process 77179 stopped
* thread #1, name = 'stock', stop reason = breakpoint 1.1
    frame #0: 0x00005555555563d3 stock`main at stock.cpp:41:11
   38  	    bolts.count += 40;
   39  	    Item& nuts = stock.find_or_add("nuts");
   40  	    nuts.count += 25;
-> 41  	    bolts.count += 10;
    	          ^
   42  	    std::cout << stock.total() << "\n";
   43  	}
```

lldb shows the lines around the place, and an arrow at the one that comes next. `b` is short for `breakpoint set`. The
long commands are always a thing, then what to do with it: `breakpoint list`, `breakpoint delete`. Tab completes them.

`v`, short for `frame variable`, shows a variable:

```
(lldb) v stock
(Stock) stock = {
  items_ = size=2 {
    [0] = (name = "bolts", count = 40)
    [1] = (name = "nuts", count = 25)
  }
}
(lldb) next
(lldb) v stock
(Stock) stock = {
  items_ = size=2 {
    [0] = (name = "bolts", count = 40)
    [1] = (name = "nuts", count = 25)
  }
}
```

(You can see private members. To the debugger, nothing is private. If a line with `error:` and `DW_TAG_member` comes
first, ignore it: lldb stumbles over a detail that GCC wrote.) `next` ran `bolts.count += 10`, and the stock did not
change. So where did the ten go? Look at `bolts` itself, and at the first item in the vector:

```
(lldb) v bolts
(Item &) bolts = 0x000055555556f2b0 (name = "", count = 50)
(lldb) v &stock.items_[0]
(Item *) &[0] = 0x000055555556f2e0
```

There are the ten. `bolts` ends in `f2b0`, and the item in the stock lives at `f2e0`. They are two different places.
The name at the old place is already empty.

Do you see what happened? The second `find_or_add` called `push_back`. The vector had room for one item, so it took a
larger piece of memory, moved everything there and gave the old piece back. `bolts` still refers to the old one. Every
write through it goes into memory that belongs to nobody. Comparing addresses is the quickest way to prove such a
thing: **if two things should be the same, print where they are.**

## Let the sanitizer lead you there

You had to suspect line 41. Build the program once more with the address sanitizer, and just run it in lldb:

```
$ g++ -std=c++20 -g -fsanitize=address stock.cpp -o stock
$ lldb stock
(lldb) run
ERROR: AddressSanitizer: heap-use-after-free on address 0x504000000030 …
READ of size 4 at 0x504000000030 thread T0
    #0 0x64f9e2e86b09 in main stock.cpp:41
…
Process 77182 stopped
* thread #1, name = 'stock', stop reason = Use of deallocated memory
```

lldb knows the sanitizer. It prints the report and **stops at that moment**, with the program still alive. The report
says which line. Now you can ask what no report answers: with which data, and in which round?

```
(lldb) bt
  * frame #0: 0x00007ffff7908a90 libasan.so.8`…
    …
    frame #5: 0x0000555555564b0a stock`main at stock.cpp:41:11
(lldb) frame select 5
(lldb) v stock
```

`bt` is the backtrace: who called whom. The first frames belong to the sanitizer itself. `frame select` moves you to
the first one that is yours, and there are your variables.

gdb does not stop at a report by itself, because the program simply ends after it. Tell the sanitizer to crash
instead, and gdb stops there:

```
ASAN_OPTIONS=abort_on_error=1 gdb stock
```

Why not always use both? The sanitizer finds the **where** without your help, but only for what is forbidden. The
debugger answers **anything**, but you have to ask. First the sanitizer, then the debugger at the place it found, and
the debugger alone if the program is wrong without doing anything forbidden.

The repair here is not to keep the reference while the vector can grow. Add first and look up again afterwards, or let
the class offer `add(name, count)`, so that no reference ever gets out.

## p and v

There are two commands for looking. `v` reads the variable straight from memory. `p` compiles your expression as C++
and can call functions, like `p stock.total()`. That can fail:

```
(lldb) p &stock.items_[0]
error: Couldn't look up symbols:
  std::vector<Item, std::allocator<Item>>::operator[](unsigned long)
```

The program never uses this `operator[]`, so the compiler never made it, and there is nothing to call. `v` does not
need it. When `p` complains, try `v`.

## Both, side by side

| You want to | gdb | lldb |
| --- | --- | --- |
| start, with input from a file | `run < input.txt` | `process launch -i input.txt` |
| stop in a function | `break Stock::total` | `b Stock::total` |
| stop at a line | `break stock.cpp:41` | `b stock.cpp:41` |
| stop only if | `break 41 if bolts.count == 40` | `breakpoint set -f stock.cpp -l 41 -c "bolts.count == 40"` |
| stop where something is thrown | `catch throw` | `breakpoint set -E C++` |
| next line, into, out, go on | `next`, `step`, `finish`, `continue` | the same |
| print a value | `print bolts` | `v bolts`, or `p bolts` |
| all local variables | `info locals` | `v` |
| change a value | `set var bolts.count = 7` | `expr bolts.count = 7` |
| who called this | `backtrace` | `bt` |
| go to a frame | `frame 2` | `frame select 2` |
| stop when it changes | `watch -l bolts.count` | `watchpoint set variable bolts.count` |
| list the stops | `info breakpoints` | `breakpoint list` |
| open a core dump | `gdb stock core` | `lldb stock -c core` |

Learn one of them well. You will find your way in the other with this table.

## Remember

- lldb: `b`, `run`, `v`, `p`, `bt`, `frame select N`, `watchpoint set variable x`. The ideas are those of gdb.
- Two things that should be the same: compare their addresses.
- A reference into a vector is dead after a `push_back` that had to make room.
- lldb stops at a sanitizer report. For gdb, set `ASAN_OPTIONS=abort_on_error=1`.
- First the sanitizer for where, then the debugger for with which data and why.
