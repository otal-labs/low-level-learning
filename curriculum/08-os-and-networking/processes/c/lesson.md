# Processes

When you type `ls` in a terminal, one program starts another. A shell does it, an editor that calls the compiler does
it, and the Run button of this app does it. A program that is running is called a **process**. It has memory of its
own, a number, and a parent that started it. On Linux, there are two separate steps to it, and the first is one of the
strangest functions you will meet.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## One goes in, two come out

`fork` makes a copy of the running process. Both copies go on from the same place.

```c run
#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    int apples = 10;
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        apples -= 3;
        printf("child:  %d apples\n", apples);
        return 0;
    }
    wait(NULL);
    printf("parent: %d apples\n", apples);
    return 0;
}
```

```output
child:  7 apples
parent: 10 apples
```

Predict the second line before you look. The child took three apples and the parent still has ten.

`fork` is called once and returns **twice**. In the child it returns 0. In the parent it returns the number of the
child, its **process id**. That is how each of them finds out who it is. `-1` means that no copy could be made.

```
           fork()
parent ──────┬──────────────── wait ──▶ prints 10
             │  copy of all        ▲
             └──▶ child: apples 7 ─┘ ends
```

From then on they have nothing in common. Every variable exists twice, at the same address, in two separate memories.
What the child changes, the parent never sees. That is the great difference from threads, and the reason why a crash
in one process does not touch another.

`wait` stops the parent until a child has ended. Without it, both would run at the same time, and nobody could say
which line comes first.

## Another program in the same process

A copy of yourself is seldom what you want. The second step is `exec`: throw away the program in this process, and
load another one.

```c run
#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        char *arguments[] = {"echo", "two", "words", NULL};
        execvp("echo", arguments);
        perror("echo");
        _exit(127);
    }
    int status = 0;
    waitpid(child, &status, 0);
    printf("echo is done\n");
    return 0;
}
```

```output
two words
echo is done
```

`execvp` takes the name of the program and the array that becomes its `argv`. By convention, the first element is the
name again, and the last must be `NULL`. The `p` means: look for it in the folders of `PATH`, as the shell does.

If it works, **`execvp` does not return.** There is nothing left to return to. So the two lines below it need no `if`:
they only run if it failed, for example because there is no such program. 127 is what shells use for "not found".
`_exit` ends the process at once. More about the underscore in a moment.

Why two steps instead of one function `start_program`? Because of the gap between them. In that gap, the child is
still your code, and can prepare things for the new program: another folder, another place for its output. The next
lessons live in this gap.

## How did it end?

`waitpid(child, &status, 0)` waits for a certain child and fills in `status`. That number is packed, and macros unpack
it:

```c run
#include <signal.h>
#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

static void report(pid_t child) {
    int status = 0;
    if (waitpid(child, &status, 0) == -1) {
        perror("waitpid");
    } else if (WIFEXITED(status)) {
        printf("ended with %d\n", WEXITSTATUS(status));
    } else if (WIFSIGNALED(status)) {
        printf("killed by signal %d\n", WTERMSIG(status));
    }
}

int main(void) {
    pid_t first = fork();
    if (first == 0) {
        _exit(3);
    }
    report(first);

    pid_t second = fork();
    if (second == 0) {
        raise(SIGKILL);
    }
    report(second);
    return 0;
}
```

```output
ended with 3
killed by signal 9
```

There are two ways to end. A process can end itself, and leaves the number that `main` returned: 0 for success,
anything up to 255 for trouble. Or the system ends it with a **signal**. Number 11 is the segmentation fault. The
number of a process that was killed by one is **not** an exit code, so ask `WIFEXITED` first. In the terminal,
`echo $?` shows the result of the last command, and a killed one appears as 128 plus the signal: 139 for a
segmentation fault.

A child that has ended keeps its entry in the system's table until somebody has asked how it ended. Until then it is
called a **zombie**. One is harmless. A server that starts a child for each request and never waits collects them,
until the table is full and `fork` fails.

## Said twice

Here is a trap that costs everybody an evening. Imagine this in your program:

```c
printf("packing ");
pid_t child = fork();
if (child == 0) {
    printf("socks\n");
    return 0;
}
wait(NULL);
printf("shoes\n");
```

It prints

```
packing socks
packing shoes
```

"packing" was written once and appears twice. `printf` does not write at once. It collects the text in a buffer, a
piece of memory in your process. `fork` copies the memory, and with it the buffer and the waiting text. Then both
processes write out their copy.

It gets worse. In a terminal, the buffer is written at each `\n`. In a file or a pipe, it waits until it is full. So a
program can look right when you try it, and say everything twice when somebody saves its output. The checks here use a
pipe, too. The rule: **`fflush(stdout)` before every `fork`.**

This also explains the underscore. `exit`, and `return` from `main`, write out the buffers first. In a child whose
`exec` has failed, that would be the parent's text again. `_exit` ends without it.

## Remember

- `fork` returns twice: 0 in the child, the child's id in the parent, -1 if it failed. The memory is a copy.
- `execvp(name, arguments)` replaces the program. The array ends with `NULL`. It returns only if it failed. Then
  `_exit(127)`.
- `waitpid(child, &status, 0)`, then `WIFEXITED` and `WEXITSTATUS`, or `WIFSIGNALED` and `WTERMSIG`.
- Wait for every child, or it stays as a zombie.
- `fflush(stdout)` before `fork`, or waiting text is printed twice.
