# Syllabus

`folder-name` (C, C++ or both): what it teaches. Lessons come in this order, and a lesson may use
everything above it.

## 1. C basics (`01-c-basics`), each in C and C++

- `first-program`: a program from its source to its output, main, printing, comments, the first compiler error.
- `variables`: a variable as a named box, int, double, char, printing them, giving a new value, uninitialised variables, const.
- `reading-input`: scanf and std::cin, what they return, checking that reading worked, prompts.
- `arithmetic`: operators, integer division, remainder, mixing int and double, casts, overflow shown by the sanitizer.
- `decisions`: if, else, comparisons, `=` and `==`, and, or, not, switch.
- `loops`: while, for, do while, off by one, nested loops, break and continue.
- `functions`: parameters, return, scope, passing by value, declarations before use.
- `arrays`: C arrays; std::array and std::vector in C++. Indexes from zero, looping, going out of bounds caught by the sanitizer.
- `text`: C strings, the ending zero, strlen, fgets, comparing; std::string in C++.
- `structs`: struct, initialising, passing them, arrays of structs, enums.
- `finding-bugs`: reading compiler messages, printing values, halving the problem, assert, reading a sanitizer report.
- `grade-book`: a small project that joins the stage: read names and marks, print a report.

## 2. Algorithms and recursion (`02-algorithms-and-recursion`), each in C and C++

- `counting-steps`: how work grows, big O by counting, linear and binary search.
- `simple-sorts`: selection and insertion sort, comparing them, stability.
- `recursion`: base case, the call stack drawn, factorial, digits, too deep.
- `merge-sort`: divide and conquer, merging, n log n.
- `quick-sort`: partitioning, bad pivots, the library's qsort and std::sort with a comparison.
- `stacks-and-queues`: on an array, ring buffer, matching brackets.
- `linked-lists`: nodes, inserting, removing, walking, against arrays. C++ with unique_ptr lightly, or indexes.
- `hash-tables`: hash function, buckets, collisions, growing. unordered_map in C++ after building one.
- `trees`: binary search tree, insert, search, walking in order.
- `graphs`: adjacency lists, breadth first and depth first search, shortest path in a maze.
- `dynamic-programming`: remember results, from recursion to a table.

## 3. Memory (`03-memory`), each in C and C++ (idiomatic in C++, but showing what is underneath)

- `addresses`: memory as numbered bytes, `&`, `*`, null, sizeof.
- `pointers-and-arrays`: decay, pointer arithmetic, passing arrays, std::span in C++.
- `the-stack`: frames, lifetime, returning the address of a local, caught by the sanitizer.
- `the-heap`: malloc, free, realloc; new and delete, and why C++ rarely writes them.
- `memory-bugs`: overflow, use after free, double free, leak, uninitialised, each with its report.
- `ownership`: who frees; conventions in C, a first unique_ptr in C++.
- `growing-array`: build a dynamic array, doubling, why it is cheap on average.
- `layout`: alignment, padding, order of members, offsetof.
- `arena`: a bump allocator, alignment, free all at once.

## 4. C systems (`04-c-systems`), C only

- `preprocessor`: macros, guards, conditional compilation, macro traps.
- `many-files`: headers, declarations and definitions, static, extern, one definition.
- `bits`: binary, hexadecimal, masks, shifts, flags.
- `integers`: two's complement, unsigned traps, fixed widths, undefined behaviour, checking before overflow.
- `function-pointers`: callbacks, tables of functions, qsort revisited.
- `files`: text and binary files, errno, partial reads, a small file format.
- `opaque-types`: hide a struct behind an API, create and destroy.
- `errors`: return codes, goto cleanup, what to report.
- `state-machines`: a table of states; a tokenizer as an example, a line of a spreadsheet as the exercise.
- `calculator`: a project: parse and evaluate expressions.

## 5. C++ bridge (`05-cpp-bridge`), C++ only

- `from-c-to-cpp`: what changes, auto, references instead of pointers, range for, no malloc.
- `references`: lvalue references, const references, when to use which.
- `classes`: members, private, invariants, constructors, const functions.
- `raii`: destructors, a file handle, scope ends everything.
- `copying`: copy constructor and assignment, a class that owns memory, the double free, rule of three.
- `operators`: comparison with `<=>`, streams, arithmetic on a small type.
- `containers`: vector, map, set, string_view, picking one.
- `namespaces-and-headers`: names, inline, organising a class in two files.

## 6. Modern C++ (`06-modern-cpp`), C++ only

- `moving`: values that can be moved from, move constructor, std::move, rule of five and of zero.
- `smart-pointers`: unique_ptr, shared_ptr, weak_ptr and cycles.
- `lambdas`: captures, algorithms, std::function and its price.
- `templates`: function and class templates, deduction, reading their errors.
- `concepts`: requires, standard concepts, better errors.
- `algorithms`: the standard algorithms and iterators, invalidation.
- `ranges`: views, pipelines, laziness, dangling.
- `optional-and-variant`: optional, variant, visit; saying what can be missing.
- `exceptions`: throw, catch, guarantees, noexcept, when to return errors instead.
- `compile-time`: constexpr, consteval, static_assert.

## 7. Design and concurrency (`07-design-and-concurrency`)

- `small-interfaces` (both): deep modules, hiding decisions, naming, one reason to change.
- `polymorphism` (C++): virtual functions, override, slicing, virtual destructors, and variant instead.
- `composition` (both): parts instead of inheritance; injecting what varies; function pointers in C.
- `testing-a-design` (both): a small test program with assert, seams, testing edges.
- `threads` (both): pthreads and std::jthread, joining, a data race caught by the thread sanitizer.
- `mutexes` (both): critical sections, lock_guard, deadlock and ordering.
- `condition-variables` (both): waiting, a bounded queue, spurious wakeups.
- `atomics` (both): counters, flags, what they do not give you.
- `thread-pool` (C++): a project from the parts above.

## 8. OS and networking (`08-os-and-networking`), C unless it says both

- `processes`: fork, exec, wait, exit codes.
- `file-descriptors`: open, read, write, partial reads, redirecting with dup2.
- `pipes`: connecting two processes.
- `signals`: handlers, what is safe in one, sigaction, stopping cleanly.
- `virtual-memory`: pages, mmap, copy on write, what a segmentation fault is.
- `small-shell`: a project: read a line, run it, one pipe.
- `sockets` (both): TCP client and server on the loopback, inside one program so that it can be checked.
- `protocols` (both): framing messages, byte order, reading exactly n bytes.
- `http-server` (both): parse a request, answer it, over a socket pair or loopback.
- `many-clients`: poll, non-blocking sockets.

## Practical bridge (`practical-bridge`)

- `compiling-and-linking` (both): the four steps, object files, undefined and duplicate symbols, libraries, nm.
- `make` (C): rules, dependencies, automatic variables, header dependencies. The exercise is a Makefile (`"build": "make"`).
- `cmake` (C++): targets, include directories, libraries, build types. The exercise is a CMakeLists.txt (`"build": "cmake"`).
- `debugging-with-gdb` (both): breakpoints, step, print, backtrace, watch, core dumps, with sessions as they look.
- `debugging-with-lldb` (both): the same tasks in lldb, a table of both, sanitizer and debugger together.
- `sanitizers` (both): address, undefined, leak, thread: what each finds and what it costs, and what none finds.
- `profiling` (both): measure first, clock, perf, reading a flame graph, optimisation levels.
- `cache-friendly-code` (both): cache lines, rows and columns, arrays of structs and structs of arrays, false sharing.
- `testing-larger-code` (both): unit and integration, a tiny test framework, fakes, fuzzing.
- `reading-a-codebase` (both): where to begin, finding things, changing safely, git blame and bisect.
