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

## A bug that depends on the data

A printer keeps its jobs in a list. `drop_finished` removes the jobs that have no pages left. It was tested with one
finished job, and it worked. Read the function and decide whether you trust it.

```c crash
#include <stdio.h>
#include <stdlib.h>

struct job {
    int id;
    int pages;
    struct job *next;
};

// Puts a new job in front of the list and returns it.
static struct job *add_job(struct job *first, int id, int pages) {
    struct job *j = malloc(sizeof *j);
    if (j == NULL) {
        exit(1);
    }
    *j = (struct job){id, pages, first};
    return j;
}

// Removes all jobs that have no pages left. Returns the new first job.
static struct job *drop_finished(struct job *first) {
    struct job *before = NULL;
    struct job *j = first;
    while (j != NULL) {
        struct job *next = j->next;
        if (j->pages == 0) {
            if (before == NULL) {
                first = next;
            } else {
                before->next = next;
            }
            free(j);
        }
        before = j;
        j = next;
    }
    return first;
}

int main(void) {
    int pages[6] = {3, 0, 5, 0, 0, 2};
    struct job *first = NULL;
    for (int i = 5; i >= 0; i--) {
        first = add_job(first, i + 1, pages[i]);
    }
    first = drop_finished(first);
    while (first != NULL) {
        struct job *next = first->next;
        printf("job %d has %d pages\n", first->id, first->pages);
        free(first);
        first = next;
    }
    return 0;
}
```

Save it as `jobs.c`. First without any sanitizer, the way a user would have it:

```
$ gcc -g jobs.c -o jobs
$ ./jobs
job 1 has 3 pages
job 3 has 5 pages
job 51129 has 21840 pages
free(): double free detected in tcache 2
Aborted (core dumped)
```

A job that nobody added, and then a crash in a loop that looks fine.

## Stop and look

```
$ lldb jobs
(lldb) breakpoint set --file jobs.c --line 30
Breakpoint 1: where = jobs`drop_finished + 74 at jobs.c:30:30, address = 0x0000000000001272
(lldb) run
Process 68301 stopped
* thread #1, name = 'jobs', stop reason = breakpoint 1.1
    frame #0: 0x0000555555555272 jobs`drop_finished(first=0x0000555555559340) at jobs.c:30:30
   27  	            if (before == NULL) {
   28  	                first = next;
   29  	            } else {
-> 30  	                before->next = next;
    	                             ^
   31  	            }
   32  	            free(j);
   33  	        }
```

lldb shows the lines around the place, and an arrow at the one that comes next. The commands are longer words: a
thing, then what to do with it, then options. `breakpoint set`, `breakpoint list`, `breakpoint delete`. For the common
ones there are short forms, `b jobs.c:30` or `b drop_finished`. And Tab completes them.

Line 30 connects the job before with the job after. Look at both:

```
(lldb) p *before
(job) {
  id = 1
  pages = 3
  next = 0x0000555555559320
}
(lldb) p *j
(job) {
  id = 2
  pages = 0
  next = 0x0000555555559300
}
```

Job 2 goes away, and job 1 is in front of it. Correct. `continue` to the next removal, and show all variables at once:

```
(lldb) continue
(lldb) frame variable
(job *) first = 0x0000555555559340
(job *) before = 0x0000555555559300
(job *) j = 0x00005555555592e0
(job *) next = 0x00005555555592c0
```

Here job 4 is removed, and job 3 is in front. Still good. Then comes job 5, which is finished as well. What is
`before` then? You could walk there. But another question is better: who sets `before`, and when? Start again with
`run`. It stops at job 2, as the first time. From there, watch the variable:

```
(lldb) run
(lldb) watchpoint set variable before
(lldb) continue
Watchpoint 1 hit:
old value: 0x0000555555559340
new value: 0x0000555555559320
   32  	            free(j);
   33  	        }
   34  	        before = j;
-> 35  	        j = next;
    	          ^
```

This is the round of job 2, whose address was `…320`. It has just been freed in line 32, and line 34 stores its
address in `before`. If the next job is finished too, line 30 writes into freed memory, and the job before both of
them still points to a job that is gone. With a single finished job nothing happens, because `before` is overwritten
in the next round.

The repair: a removed job must not become `before`. Line 34 belongs into an `else`.

## Let the sanitizer lead you there

You had to know that `drop_finished` was the place to look. Build the program once more, with the address sanitizer,
and just run it in lldb:

```
$ gcc -g -fsanitize=address jobs.c -o jobs
$ lldb jobs
(lldb) run
==68298==ERROR: AddressSanitizer: heap-use-after-free on address 0x502000000058 …
WRITE of size 8 at 0x502000000058 thread T0
    #0 0x5555555554c8 in drop_finished jobs.c:30
…
Process 68298 stopped
* thread #1, name = 'jobs', stop reason = Use of deallocated memory
```

lldb knows the sanitizer. It prints the report and **stops at that moment**, with the program still alive. The report
says which line. Now you can ask the question that no report answers: with which data?

```
(lldb) bt
  * frame #0: 0x00007ffff7908a90 libasan.so.8`…
    …
    frame #5: 0x00005555555554c9 jobs`drop_finished(first=0x00005020000000b0) at jobs.c:30:30
    frame #6: 0x00005555555557bd jobs`main at jobs.c:46:13
(lldb) frame select 5
(lldb) p *j
(job) {
  id = 5
  pages = 0
  next = 0x0000502000000010
}
```

It was job 5, the second finished job in a row. In a list of thousands, that is the clue that solves it. The first
frames belong to the sanitizer itself. Go to the first one that is yours.

gdb does not stop at a report by itself, because the program simply ends after it. Tell the sanitizer to crash
instead, and gdb stops there:

```
ASAN_OPTIONS=abort_on_error=1 gdb jobs
```

Why not always use both? The sanitizer finds the **where** without your help, but only for what is forbidden. The
debugger answers **anything**, but you have to ask. First the sanitizer, then the debugger at the place it found, and
the debugger alone if the program is wrong without doing anything forbidden.

## Both, side by side

| You want to | gdb | lldb |
| --- | --- | --- |
| start, with input from a file | `run < input.txt` | `process launch -i input.txt` |
| stop in a function | `break drop_finished` | `b drop_finished` |
| stop at a line | `break jobs.c:30` | `b jobs.c:30` |
| stop only if | `break 26 if j->pages == 0` | `breakpoint set -f jobs.c -l 26 -c "j->pages == 0"` |
| next line, into, out, go on | `next`, `step`, `finish`, `continue` | the same |
| print a value | `print *j` | `p *j` |
| all local variables | `info locals` | `frame variable`, or `v` |
| change a value | `set var j->pages = 1` | `expr j->pages = 1` |
| who called this | `backtrace` | `bt` |
| go to a frame | `frame 2` | `frame select 2` |
| stop when it changes | `watch before` | `watchpoint set variable before` |
| raw bytes behind a pointer | `x/12cb p` | `x/12cb p`, or `memory read -c 12 p` |
| list the stops | `info breakpoints` | `breakpoint list` |
| open a core dump | `gdb jobs core` | `lldb jobs -c core` |

Learn one of them well. You will find your way in the other with this table.

## Remember

- lldb: `b`, `run`, `p`, `v`, `bt`, `frame select N`, `watchpoint set variable x`. The ideas are those of gdb.
- A test with one of everything is not enough. Try none, one, and two in a row.
- lldb stops at a sanitizer report. For gdb, set `ASAN_OPTIONS=abort_on_error=1`.
- First the sanitizer for where, then the debugger for with which data and why.
