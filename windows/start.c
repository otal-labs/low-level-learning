/* Goes into every program that a learner builds on Windows, and has it behave as on the other systems: what it prints is seen at once and is the
 * same bytes, an assertion says what it says elsewhere, and memory that nobody freed is found, which AddressSanitizer does not do here. */
#define _WIN32_WINNT 0x0A00
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <psapi.h>
#include <tlhelp32.h>
#include <fcntl.h>
#include <io.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <signal.h>

static int (*hooks)(void (*)(const volatile void *, size_t), void (*)(const volatile void *));
static size_t (*allocated)(void *, void **, size_t, int *);
static void (*describe)(void *, const char *, char *, size_t);

static void say(const char *text) { _write(2, text, (unsigned)strlen(text)); }

/* The blocks that are in use, by their address. It is full at half of its places, and then nothing is said about leaks. */
enum { PLACES = 1 << 20, FRAMES = 24 };
#define GONE ((void *)1)
typedef struct { void *at; size_t size; int seen; } Block; /* seen: a pointer leads to it, 2 when only from one that is lost */
static Block *blocks;
static size_t used;
static int full;
static SRWLOCK lock = SRWLOCK_INIT;

static size_t place(const void *at) { return (size_t)(((uintptr_t)at >> 4) * 0x9E3779B97F4A7C15u >> 44) % PLACES; }

static Block *find(const void *at) {
    for (size_t i = place(at);; i = (i + 1) % PLACES) {
        if (blocks[i].at == at) return &blocks[i];
        if (!blocks[i].at) return NULL;
    }
}

static void took(const volatile void *at, size_t size) {
    if (!at || full) return;
    AcquireSRWLockExclusive(&lock);
    size_t i = place((const void *)at);
    while (blocks[i].at && blocks[i].at != GONE && blocks[i].at != at) i = (i + 1) % PLACES;
    if (!blocks[i].at && ++used > PLACES / 2) full = 1;
    blocks[i] = (Block){(void *)at, size, 0};
    ReleaseSRWLockExclusive(&lock);
}

static void gave(const volatile void *at) {
    if (!at || full) return;
    AcquireSRWLockExclusive(&lock);
    Block *b = find((const void *)at);
    if (b) b->at = GONE;
    ReleaseSRWLockExclusive(&lock);
}

static Block **found;
static size_t nfound;

static void *(*begins)(const void *);
static char *lowest = (char *)UINTPTR_MAX, *highest;

/* Everything that looks like an address inside of a block is taken for a pointer to it. */
static void look(void *const *from, void *const *to, int seen) {
    for (; from < to; from++) {
        char *at = *from;
        if (at < lowest || at >= highest) continue;
        Block *b = find(at);
        if (!b && (at = begins(at))) b = find(at);
        if (b && !b->seen) { b->seen = seen; found[nfound++] = b; }
    }
}

static void inside(const Block *b, int seen) { look((void **)b->at, (void **)b->at + b->size / sizeof(void *), seen); }

static void follow(int seen) {
    while (nfound) inside(found[--nfound], seen);
}

static HMODULE app, sanitizer;

static void globals(HMODULE m) {
    IMAGE_NT_HEADERS *nt = (void *)((char *)m + ((IMAGE_DOS_HEADER *)m)->e_lfanew);
    IMAGE_SECTION_HEADER *s = IMAGE_FIRST_SECTION(nt);
    for (int i = 0; i < nt->FileHeader.NumberOfSections; i++) {
        if (!(s[i].Characteristics & IMAGE_SCN_MEM_WRITE)) continue;
        char *from = (char *)m + s[i].VirtualAddress, *to = from + s[i].Misc.VirtualSize;
        MEMORY_BASIC_INFORMATION at;
        for (char *p = from; p < to && VirtualQuery(p, &at, sizeof at); p = (char *)at.BaseAddress + at.RegionSize) {
            char *end = (char *)at.BaseAddress + at.RegionSize;
            if (at.State == MEM_COMMIT && !(at.Protect & (PAGE_NOACCESS | PAGE_GUARD)) && p + sizeof(void *) <= to) look((void **)p, (void **)(end < to ? end : to - (uintptr_t)to % 8), 1);
        }
    }
}

static HMODULE module(void *code) {
    HMODULE m = NULL;
    GetModuleHandleExA(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS | GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, code, &m);
    return m;
}

/* A block is the learner's when their program or the C++ library on its behalf asked for it, and not what the C library keeps for itself. */
static int theirs(void **stack, size_t n) {
    for (size_t i = 0; i < n; i++) {
        HMODULE m = module(stack[i]);
        if (m == app) return 1;
        if (m == sanitizer) continue;
        char name[MAX_PATH] = "";
        GetModuleBaseNameA(GetCurrentProcess(), m, name, sizeof name);
        if (_strnicmp(name, "libc++", 6)) return 0;
    }
    return 0;
}

extern int main(void) __attribute__((weak));

/* When main has returned, its variables are gone, though what they held still lies on the stack. After a call of exit they are not. */
static int inside_main(void) {
    void *calls[62];
    int n = CaptureStackBackTrace(0, 62, calls, NULL);
    for (int i = 0; i < n; i++) {
        DWORD64 base;
        RUNTIME_FUNCTION *f = RtlLookupFunctionEntry((DWORD64)calls[i], &base, NULL);
        if (f && (void *)(base + f->BeginAddress) == (void *)main) return 1;
    }
    return 0;
}

/* What only another thread holds is not lost. It is stopped while its stack is copied and not for the look, since it may have a lock that the look needs. */
static void threads(void) {
    enum { MOST = 8 << 20 };
    char *copy = VirtualAlloc(NULL, MOST, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);
    if (!copy) return;
    HANDLE all = CreateToolhelp32Snapshot(TH32CS_SNAPTHREAD, 0);
    THREADENTRY32 t = {.dwSize = sizeof t};
    for (BOOL more = all != INVALID_HANDLE_VALUE && Thread32First(all, &t); more; more = Thread32Next(all, &t)) {
        if (t.th32OwnerProcessID != GetCurrentProcessId() || t.th32ThreadID == GetCurrentThreadId()) continue;
        HANDLE thread = OpenThread(THREAD_SUSPEND_RESUME | THREAD_GET_CONTEXT, FALSE, t.th32ThreadID);
        if (!thread) continue;
        if (SuspendThread(thread) != (DWORD)-1) {
            _Alignas(16) CONTEXT now = {.ContextFlags = CONTEXT_FULL};
            MEMORY_BASIC_INFORMATION at;
            SIZE_T size = 0;
            int known = GetThreadContext(thread, &now);
            char *stack = (char *)(now.Rsp & ~7ull);
            if (known && VirtualQuery(stack, &at, sizeof at) && at.State == MEM_COMMIT) {
                size = (char *)at.BaseAddress + at.RegionSize - stack;
                if (!ReadProcessMemory(GetCurrentProcess(), stack, copy, size < MOST ? size : MOST, &size)) size = 0;
            }
            ResumeThread(thread);
            if (known) look((void **)&now.Rax, (void **)&now.Rip, 1);
            look((void **)copy, (void **)copy + size / sizeof(void *), 1);
        }
        CloseHandle(thread);
    }
    if (all != INVALID_HANDLE_VALUE) CloseHandle(all);
    VirtualFree(copy, 0, MEM_RELEASE);
}

static void leaks(void) {
    static HMODULE modules[256];
    DWORD size = 0;
    AcquireSRWLockExclusive(&lock);
    int ended = full;
    full = 1; /* nothing is counted from here on */
    ReleaseSRWLockExclusive(&lock);
    if (ended) return;
    fflush(NULL);
    found = VirtualAlloc(NULL, sizeof *found * PLACES / 2, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);
    if (!found || !K32EnumProcessModules(GetCurrentProcess(), modules, sizeof modules, &size)) return;
    for (size_t i = 0; i < PLACES; i++) {
        if (!blocks[i].at || blocks[i].at == GONE) continue;
        char *from = blocks[i].at, *to = from + blocks[i].size + 1;
        if (from < lowest) lowest = from;
        if (to > highest) highest = to;
    }
    for (size_t i = 0; i < size / sizeof *modules && i < 256; i++)
        if (modules[i] != sanitizer) globals(modules[i]);
    if (inside_main()) {
        ULONG_PTR low, high;
        GetCurrentThreadStackLimits(&low, &high);
        look((void **)__builtin_frame_address(0), (void **)high, 1);
    }
    threads();
    follow(1);
    for (size_t i = 0; i < PLACES; i++) {
        if (!blocks[i].at || blocks[i].at == GONE || blocks[i].seen == 1) continue;
        int seen = blocks[i].seen;
        blocks[i].seen = 3; /* not from itself */
        inside(&blocks[i], 2);
        blocks[i].seen = seen;
        nfound = 0;
    }

    size_t bytes = 0, count = 0;
    int begun = 0;
    for (size_t i = 0; i < PLACES; i++) {
        Block *b = &blocks[i];
        if (!b->at || b->at == GONE || b->seen == 1) continue;
        void *stack[FRAMES];
        int thread;
        size_t n = allocated(b->at, stack, FRAMES, &thread);
        if (!theirs(stack, n)) continue;
        if (!begun++) say("\n=================================================================\n==1==ERROR: LeakSanitizer: detected memory leaks\n\n");
        char line[2048];
        if (count++ < 8) {
            snprintf(line, sizeof line, "%s leak of %zu byte(s) in 1 object(s) allocated from:\n", b->seen ? "Indirect" : "Direct", b->size);
            say(line);
            for (size_t k = 0; k < n; k++) {
                describe(stack[k], "%f %S", line, sizeof line - 2);
                char number[32];
                snprintf(number, sizeof number, "    #%zu %p in ", k, stack[k]);
                say(number), say(line), say("\n");
                if (!strncmp(line, "main ", 5)) break;
            }
            say("\n");
        }
        bytes += b->size;
    }
    if (!begun) return;
    char line[128];
    snprintf(line, sizeof line, "SUMMARY: AddressSanitizer: %zu byte(s) leaked in %zu allocation(s).\n", bytes, count);
    say(line);
    _exit(23);
}

/* The sanitizer does not see what the C library of Windows reads and writes for a program, so it is asked here. */
static void *(*poisoned)(void *, size_t);
static void (*bad_read)(void *, size_t), (*bad_write)(void *, size_t);

static void reads(const void *at, size_t size) {
    if (size && poisoned((void *)at, size)) bad_read((void *)at, size);
}

static void writes(void *at, size_t size) {
    if (size && poisoned(at, size)) bad_write(at, size);
}

static size_t upto(const char *text, size_t most) {
    size_t n = 0;
    while (n < most && !poisoned((void *)(text + n), 1) && text[n]) n++;
    return n < most ? n + 1 : n;
}

/* One % of a format. The arguments of a function with ... have 8 bytes each here. */
typedef struct { char kind; int star, size; size_t most; } Part;

static const char *part(const char *f, Part *p, const uint64_t **args, int scans) {
    *p = (Part){.most = SIZE_MAX, .size = 4};
    f += strspn(f, scans ? "" : "-+ #0'");
    if (*f == '*') p->star = 1, f++, *args += !scans;
    size_t width = strtoul(f, (char **)&f, 10);
    if (scans && width) p->most = width;
    if (*f == '.') {
        if (f[1] == '*') p->most = (size_t)(int)*(*args)++, f += 2;
        else p->most = strtoul(f + 1, (char **)&f, 10);
    }
    for (; *f && strchr("hlLjztIw", *f); f++) p->size = *f == 'h' ? p->size / 2 : *f == 'l' ? (p->size == 4 ? 5 : 8) : 8;
    p->kind = *f ? *f++ : 0;
    if (p->size == 5) p->size = strchr("aefgAEFG", p->kind) ? 8 : 4;
    if (p->kind == '[') {
        f += *f == '^';
        f += *f == ']';
        while (*f && *f++ != ']') {}
    }
    return f;
}

static void prints(const char *f, const uint64_t *args) {
    if (!f) return;
    while ((f = strchr(f, '%'))) {
        Part p;
        int wide = f[1] == 'l';
        f = part(f + 1, &p, &args, 0);
        if (p.kind == '%' || !p.kind) continue;
        const char *text = (const char *)*args++;
        if (p.kind == 's' && !wide && text) reads(text, upto(text, p.most));
    }
}

static int (*vfprintf_)(uint64_t, FILE *, const char *, void *, va_list);
static int (*vsprintf_)(uint64_t, char *, size_t, const char *, void *, va_list);
static int (*vfscanf_)(uint64_t, FILE *, const char *, void *, va_list);
static int (*vsscanf_)(uint64_t, const char *, size_t, const char *, void *, va_list);
static size_t (*fwrite_)(const void *, size_t, size_t, FILE *);
static size_t (*fread_)(void *, size_t, size_t, FILE *);
static int (*fputs_)(const char *, FILE *), (*puts_)(const char *);
static char *(*fgets_)(char *, int, FILE *);

static int our_vfprintf(uint64_t options, FILE *to, const char *format, void *locale, va_list args) {
    prints(format, (const uint64_t *)args);
    return vfprintf_(options, to, format, locale, args);
}

static int our_vsprintf(uint64_t options, char *to, size_t size, const char *format, void *locale, va_list args) {
    prints(format, (const uint64_t *)args);
    int n = vsprintf_(options, to, size, format, locale, args);
    if (to && n >= 0) writes(to, (size_t)n + 1 < size ? (size_t)n + 1 : size);
    return n;
}

static void stored(const char *f, const uint64_t *args, int before, int filled) {
    while ((f = strchr(f, '%'))) {
        Part p;
        f = part(f + 1, &p, &args, 1);
        if (p.kind == '%' || !p.kind || p.star) continue;
        void *to = (void *)*args++;
        int text = p.kind == 's' || p.kind == '[';
        if (before) {
            size_t size = p.kind == 'c' ? (p.most == SIZE_MAX ? 1 : p.most) : text ? 1 : (size_t)p.size;
            if ((uintptr_t)to < 65536) *(volatile char *)to = 0; /* the library would say nothing */
            writes(to, size);
        } else if (filled-- > 0 && text) {
            writes(to, upto(to, SIZE_MAX));
        }
    }
}

static int our_vfscanf(uint64_t options, FILE *from, const char *format, void *locale, va_list args) {
    stored(format, (const uint64_t *)args, 1, 0);
    int n = vfscanf_(options, from, format, locale, args);
    stored(format, (const uint64_t *)args, 0, n);
    return n;
}

static int our_vsscanf(uint64_t options, const char *from, size_t size, const char *format, void *locale, va_list args) {
    if (from) reads(from, upto(from, size));
    stored(format, (const uint64_t *)args, 1, 0);
    int n = vsscanf_(options, from, size, format, locale, args);
    stored(format, (const uint64_t *)args, 0, n);
    return n;
}

static size_t our_fwrite(const void *from, size_t size, size_t n, FILE *to) { return reads(from, size * n), fwrite_(from, size, n, to); }
static int our_fputs(const char *text, FILE *to) { return reads(text, upto(text, SIZE_MAX)), fputs_(text, to); }
static int our_puts(const char *text) { return reads(text, upto(text, SIZE_MAX)), puts_(text); }

static size_t our_fread(void *to, size_t size, size_t n, FILE *from) {
    size_t got = fread_(to, size, n, from);
    return writes(to, size * got), got;
}

static char *our_fgets(char *to, int size, FILE *from) {
    char *got = fgets_(to, size, from);
    if (got) writes(to, upto(to, (size_t)size));
    return got;
}

static const struct { const char *name; void *ours, **theirs; } calls[] = {
    {"__stdio_common_vfprintf", our_vfprintf, (void **)&vfprintf_}, {"__stdio_common_vsprintf", our_vsprintf, (void **)&vsprintf_},
    {"__stdio_common_vfscanf", our_vfscanf, (void **)&vfscanf_},    {"__stdio_common_vsscanf", our_vsscanf, (void **)&vsscanf_},
    {"fwrite", our_fwrite, (void **)&fwrite_},                      {"fread", our_fread, (void **)&fread_},
    {"fputs", our_fputs, (void **)&fputs_},                         {"puts", our_puts, (void **)&puts_},
    {"fgets", our_fgets, (void **)&fgets_},
};

/* Has a module call ours, by its table of what it takes from others. */
static void between(HMODULE m) {
    if (!m) return;
    char *base = (char *)m;
    IMAGE_NT_HEADERS *nt = (void *)(base + ((IMAGE_DOS_HEADER *)m)->e_lfanew);
    DWORD at = nt->OptionalHeader.DataDirectory[IMAGE_DIRECTORY_ENTRY_IMPORT].VirtualAddress;
    if (!at) return;
    for (IMAGE_IMPORT_DESCRIPTOR *d = (void *)(base + at); d->Name; d++) {
        IMAGE_THUNK_DATA *name = (void *)(base + d->OriginalFirstThunk), *call = (void *)(base + d->FirstThunk);
        for (; d->OriginalFirstThunk && name->u1.AddressOfData; name++, call++) {
            if (IMAGE_SNAP_BY_ORDINAL(name->u1.Ordinal)) continue;
            const char *wanted = (const char *)((IMAGE_IMPORT_BY_NAME *)(base + name->u1.AddressOfData))->Name;
            for (size_t i = 0; i < sizeof calls / sizeof *calls; i++) {
                DWORD old;
                if (strcmp(wanted, calls[i].name) || !VirtualProtect(&call->u1.Function, 8, PAGE_READWRITE, &old)) continue;
                *calls[i].theirs = (void *)call->u1.Function;
                call->u1.Function = (ULONGLONG)calls[i].ours;
                VirtualProtect(&call->u1.Function, 8, old, &old);
            }
        }
    }
}

/* For a pointer that leads nowhere the sanitizer looks up the byte before the instruction, which is often its own check and has no line. */
static void reported(const char *text) {
    const char *at = strstr(text, "access-violation on") ? strstr(text, "(pc 0x") : NULL;
    if (!at) return;
    char before[512], line[512];
    char *pc = (char *)(uintptr_t)strtoull(at + 4, NULL, 16);
    describe(pc, "%l", before, sizeof before);
    describe(pc + 1, "%l", line, sizeof line); /* it takes what it gets for the place after a call */
    if (atoi(before) || !atoi(line)) return;
    describe(pc + 1, "    #0 %p in %f %S\n", line, sizeof line);
    say(line);
}

/* Where abort was called is only said for C++: an uncaught exception has no other way to its line. The code is the one Windows has for it. */
static void aborted(int signal) {
    (void)signal;
    void (*trace)(void) = sanitizer ? (void (*)(void))(void *)GetProcAddress(sanitizer, "__sanitizer_print_stack_trace") : NULL;
    const char *options = getenv("ASAN_OPTIONS");
    fflush(NULL);
    if (trace && options && strstr(options, "handle_abort=1")) {
        say("=================================================================\n==1==ERROR: AddressSanitizer: ABRT on unknown address\n");
        trace();
    }
    TerminateProcess(GetCurrentProcess(), 0xC0000409);
}

/* The C library's own words for it have another order. */
void __cdecl lesson_assert(const char *what, const char *file, unsigned line) {
    char text[2048];
    fflush(NULL);
    snprintf(text, sizeof text, "%s:%u: Assertion `%s' failed.\n", file, line, what);
    say(text);
    abort();
}
void(__cdecl *__imp_lesson_assert)(const char *, const char *, unsigned) = lesson_assert; /* its header looks for it in a library */

__attribute__((constructor(101))) static void start(void) {
    DWORD mode;
    SetErrorMode(SEM_FAILCRITICALERRORS | SEM_NOGPFAULTERRORBOX);
    _set_abort_behavior(0, _WRITE_ABORT_MSG | _CALL_REPORTFAULT);
    signal(SIGABRT, aborted);
    ULONG spare = 256 * 1024; /* for who says that the stack is full */
    SetThreadStackGuarantee(&spare);
    _fmode = _O_BINARY;
    for (int i = 0; i < 3; i++)
        if (i || !GetConsoleMode(GetStdHandle(STD_INPUT_HANDLE), &mode)) _setmode(i, _O_BINARY); /* a key Enter is two characters */
    SetConsoleCP(CP_UTF8);
    SetConsoleOutputCP(CP_UTF8);
    setvbuf(stdout, NULL, _IONBF, 0);

    app = GetModuleHandleA(NULL);
    sanitizer = GetModuleHandleA("libclang_rt.asan_dynamic-x86_64.dll");
    if (!sanitizer) return;
    poisoned = (void *)GetProcAddress(sanitizer, "__asan_region_is_poisoned");
    bad_read = (void *)GetProcAddress(sanitizer, "__asan_report_load_n");
    bad_write = (void *)GetProcAddress(sanitizer, "__asan_report_store_n");
    if (poisoned && bad_read && bad_write) between(app), between(GetModuleHandleA("libc++.dll"));
    hooks = (void *)GetProcAddress(sanitizer, "__sanitizer_install_malloc_and_free_hooks");
    allocated = (void *)GetProcAddress(sanitizer, "__asan_get_alloc_stack");
    describe = (void *)GetProcAddress(sanitizer, "__sanitizer_symbolize_pc");
    void (*tell)(void (*)(const char *)) = (void *)GetProcAddress(sanitizer, "__asan_set_error_report_callback");
    if (tell && describe) tell(reported);
    blocks = VirtualAlloc(NULL, sizeof *blocks * PLACES, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);
    begins = (void *)GetProcAddress(sanitizer, "__sanitizer_get_allocated_begin");
    if (!hooks || !begins || !allocated || !describe || !blocks) return;
    hooks(took, gave);
    atexit(leaks);
}
