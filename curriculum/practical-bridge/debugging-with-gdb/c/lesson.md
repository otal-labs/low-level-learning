# Debugging with gdb

A line with `printf` answers one question. For the next one you change the program, compile, and run again. In a large
project that takes minutes each time, and the crash you are after may come once in an hour. A **debugger** turns this
round. It stops the program in the middle of its work, and then you ask as many questions as you like.

You need a terminal for this lesson, and gdb: `sudo apt install gdb`, or on Arch `sudo pacman -S gdb`. Do not only read the sessions, type them. Save
this as `lockers.c`:

<!-- mac: gdb does not run on the newer ones with a processor of Apple's. Read the sessions to see how a debugger is used, and type those of the next lesson, "Debugging with lldb". -->
<!-- windows: the terminal of the app has lldb and no gdb. Read the sessions to see how a debugger is used, and type those of the next lesson, "Debugging with lldb". -->

```c run
#include <stdio.h>
#include <string.h>

struct locker {
    char owner[8];
    int code;
};

void set_owner(struct locker *l, const char *name) {
    strcpy(l->owner, name);
}

int main(void) {
    struct locker lockers[3] = {0};
    const char *names[3] = {"Ines", "Bartholomew", "Tomas"};
    for (int i = 0; i < 3; i++) {
        lockers[i].code = 1000 + i;
    }
    for (int i = 0; i < 3; i++) {
        set_owner(&lockers[i], names[i]);
    }
    for (int i = 0; i < 3; i++) {
        printf("%s has code %d\n", lockers[i].owner, lockers[i].code);
    }
    return 0;
}
```

```output
Ines has code 1000
Bartholomew has code 7824749
Tomas has code 1002
```

The codes should be 1000, 1001 and 1002. This program ran with the sanitizers on, and they said nothing. Perhaps you
see the reason already. Go on as if you did not: the way to it is what you are here for.

## Start it under gdb

```
gcc -g lockers.c -o lockers
gdb lockers
```

`-g` puts a table into the program that says which instruction belongs to which line. Without it, gdb can only show
you functions. Leave out `-O2` while you are debugging. An optimised program no longer does things line by line, and
gdb jumps around in it.

gdb shows a prompt, `(gdb)`. Nothing runs yet. Tell it first where to stop, then start:

```
(gdb) break set_owner
Breakpoint 1 at 0x119d: file lockers.c, line 10.
(gdb) run
Breakpoint 1, set_owner (l=0x7fffffffdb50, name=0x555555556004 "Ines") at lockers.c:10
10	    strcpy(l->owner, name);
```

(If gdb asks about "debuginfod", answer `n`.) A **breakpoint** is a place where the program stops. It can be a
function or a line: `break 20`. You see the arguments of this call and the line that comes next. **It has not run
yet.** That confuses everybody once.

## Walk and look

```
(gdb) next
11	}
(gdb) print *l
$1 = {owner = "Ines\000\000\000", code = 1000}
(gdb) continue
Breakpoint 1, set_owner (l=0x7fffffffdb5c, name=0x555555556009 "Bartholomew") at lockers.c:10
10	    strcpy(l->owner, name);
```

`next` runs one line. `print` takes nearly any expression of C, here the whole struct behind a pointer. `\000` is a
byte with the value zero. `continue` runs on to the next breakpoint. This is the second locker, the one that ends up
wrong. Look before and after:

```
(gdb) print *l
$2 = {owner = "\000\000\000\000\000\000\000", code = 1001}
(gdb) next
11	}
(gdb) print *l
$3 = {owner = "Bartholo", code = 7824749}
```

One line of the program, and the code changed. The line only copies a name. Now look at the bytes, twelve of them, as
characters:

```
(gdb) x/12cb l->owner
0x7fffffffdb5c:	66 'B'	97 'a'	114 'r'	116 't'	104 'h'	111 'o'	108 'l'	111 'o'
0x7fffffffdb64:	109 'm'	101 'e'	119 'w'	0 '\000'
```

`owner` has room for eight. The other four bytes, `mew` and the ending zero, lie where `code` lives. The address
sanitizer does not see it, because it watches the borders between variables, and this is a border **inside** of one.
The write went from the locker into the same locker.

`step` is the sister of `next`. If the line calls a function of yours, `next` runs the whole call and `step` goes into
it. Went in by mistake? `finish` runs to the end of the function and shows what it returned.

## Who changed this?

In this program you could walk to the place. In a program with a hundred thousand lines you know only: this value is
right at the start and wrong at the end. For that, there is the **watchpoint**. Leave gdb with `quit` and start it
again:

```
(gdb) break 19
(gdb) run
19	    for (int i = 0; i < 3; i++) {
(gdb) watch lockers[1].code
Hardware watchpoint 2: lockers[1].code
(gdb) continue

Hardware watchpoint 2: lockers[1].code

Old value = 1001
New value = 7824749
__strcpy_evex () at ../sysdeps/x86_64/multiarch/strcpy-evex.S:225
(gdb) backtrace
#0  __strcpy_evex () at ../sysdeps/x86_64/multiarch/strcpy-evex.S:225
#1  0x00005555555551b0 in set_owner (l=0x7fffffffdb5c, name=0x555555556009 "Bartholomew") at lockers.c:10
#2  0x0000555555555270 in main () at lockers.c:20
```

You asked "stop when this changes", and the processor itself kept watch. It costs almost no time. The value was
changed somewhere in `strcpy`, a function you have never seen from inside. **backtrace** says how the program got
there: `main` called `set_owner` in line 20, which called `strcpy` in line 10. Read it from the top and look for the
first line that is yours, as you do with a sanitizer report.

This is the tool that `printf` cannot replace. With `printf` you have to know where to look.

## Only the interesting time

A loop runs ten thousand times, and it goes wrong in round 7 312. Give the breakpoint a condition, again in a new gdb:

```
(gdb) break 20 if i == 1
(gdb) run
Breakpoint 1, main () at lockers.c:20
20	        set_owner(&lockers[i], names[i]);
(gdb) print names[i]
$1 = 0x555555556009 "Bartholomew"
```

## A crash

Now a program that dies. There are four places in the array, and only three were filled:

```c crash
#include <stdio.h>
#include <string.h>

struct stop {
    const char *name;
    int minutes;
};

int name_width(const struct stop *s) {
    return (int)strlen(s->name);
}

int widest(const struct stop stops[], int count) {
    int best = 0;
    for (int i = 0; i < count; i++) {
        int width = name_width(&stops[i]);
        if (width > best) {
            best = width;
        }
    }
    return best;
}

int main(void) {
    struct stop stops[4] = {{"Harbour", 0}, {"Museum", 6},
        {"Old mill", 11}};
    printf("%d\n", widest(stops, 4));
    return 0;
}
```

Save it as `route.c`, build it with `-g`, and just `run` it in gdb. No breakpoint is needed. gdb stops where it
crashes:

```
Program received signal SIGSEGV, Segmentation fault.
(gdb) backtrace
#0  __strlen_evex () at ../sysdeps/x86_64/multiarch/strlen-evex-base.S:81
#1  0x00005555555551a8 in name_width (s=0x7fffffffdb60) at route.c:10
#2  0x00005555555551e8 in widest (stops=0x7fffffffdb30, count=4) at route.c:16
#3  0x0000555555555279 in main () at route.c:26
(gdb) frame 1
10	    return (int)strlen(s->name);
(gdb) print *s
$1 = {name = 0x0, minutes = 0}
(gdb) frame 2
16	        int width = name_width(&stops[i]);
(gdb) info locals
width = 8
i = 3
best = 8
```

`frame 1` moves you to that call, with its own variables. `up` and `down` go one step. `info locals` shows all
variables of the function. The name is null, and `i` is 3: the fourth stop, which nobody filled. The line that crashed
is innocent. The mistake is the 4 in line 27. Walking up through the frames, and asking at each one "is this still
right?", is how most crashes are solved.

## After the fact

A crashed program can leave a **core dump**: a file with all of its memory at that moment. So you can look at a crash
that happened last night, or on another machine.

```
ulimit -c unlimited
./route
Segmentation fault (core dumped)
```

The first line allows it in this terminal. Where the file goes depends on the system. Ubuntu puts it into
`/var/lib/apport/coredump`, under a long name that begins with `core.` and has the program's name in it. Give gdb
both, the program and that file: `gdb route /var/lib/apport/coredump/core.…`. On other systems `systemd-coredump`
collects them, and `coredumpctl debug route` opens the last one. You land in the same place as above, with
`backtrace`, `frame` and `print`. Only `next` and `continue` do not work. It is a photograph and no running program.

## Remember

- Build with `-g` and without optimisation. `break` a function or a line, then `run`.
- `next` over a call, `step` into it, `finish` out of it, `continue` to the next stop. The line you see has not run
  yet.
- `print` anything, `info locals` for all, `x/12cb` for raw bytes.
- `backtrace`, then `frame N`: the crash is at the top, the cause is often further down.
- `watch x` finds who changes x. `break 20 if i == 1` waits for the round you want.
