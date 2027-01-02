/* Finds data races in programs that clang built with its thread instrumentation, on Windows, where LLVM has no runtime for that. The
 * compiler puts a call in front of every access to memory. Here each access is compared with the last ones to the same place: two that no
 * synchronisation puts in an order, at least one of them a write, are a race. The report has the words of ThreadSanitizer, and the
 * program ends at the first one.
 *
 * The order comes from vector clocks. Every thread counts its epochs, and knows up to which epoch of every other thread it has seen
 * everything. What a thread releases (a mutex, an atomic variable, its own end) carries that knowledge to whoever acquires it. */
#define _WIN32_WINNT 0x0A00
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <io.h>
#include <malloc.h>
#include <pthread.h>
#include <semaphore.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

extern void __sanitizer_symbolize_pc(void *pc, const char *format, char *text, size_t size);
extern void _ZN7__ubsan27InitAsStandaloneIfNecessaryEv(void); /* before it, the line above finds no names */
extern const IMAGE_DOS_HEADER __ImageBase;
extern const IMAGE_TLS_DIRECTORY _tls_used;
extern ULONG _tls_index;

#define HERE ((uintptr_t)__builtin_return_address(0))

enum {
    EXIT_CODE = 66,
    THREADS = 1024,      /* that are alive at the same time */
    FRESH_THREADS = 256, /* from here on, the place of an ended thread is used again */
    CALLS = 4096,        /* deeper ones are left out of a report */
    HELD = 64,
    NODES = 1 << 20,
    STRIPES = 1024,
    CELLS = 65536 / 8,
    SLOTS = 4,
};

enum { READ = 0, WRITE = 1, ATOMIC = 2 };

typedef struct { uint32_t count, room, *at; } Clock;

/* A place in the program with the calls that led there, the innermost in calls. */
typedef struct { uint32_t calls; uintptr_t pc; } Where;

typedef struct { uintptr_t pc; uint32_t node; } Call;

typedef struct Thread {
    struct Thread *older, *maker;
    Where made;
    uint32_t slot, first, epoch; /* first is its first epoch. An earlier thread may have had the same slot */
    int number;
    Clock seen;
    Clock loaded, fenced; /* what relaxed loads would acquire and relaxed stores release, with a fence */
    Call *calls;
    int depth;
    uintptr_t held[HELD];
    int holds;
    HANDLE system; /* signalled when it has ended */
    DWORD id;
    uintptr_t handle; /* what the program knows it by */
    bool posix, settled, failed; /* settled: joined or detached. failed: the system did not start it */
    union { void *(*posix)(void *); unsigned(__stdcall *windows)(void *); } run;
    void *argument;
    void (*once)(void);
    void *flag;
} Thread;

/* One of the last accesses to eight bytes. who has everything that is compared: epoch, slot of the thread, mask of the bytes, kind. */
typedef struct { uint64_t who; uint32_t calls, pc; } Slot;

typedef struct Lock Lock;
typedef struct Edge { struct Edge *next; Lock *to; Where where; const Thread *thread; } Edge;

/* A mutex in the graph of who was locked while holding whom. */
struct Lock { Edge *edges; uintptr_t at; uint32_t visited; };

/* What is known about an address that threads synchronise with. */
typedef struct Sync {
    struct Sync *next;
    uintptr_t at;
    Clock clock, readers;
    Thread *owner;
    int depth;
    bool again; /* may be locked again by its owner */
    Where where;
    Lock *lock;
} Sync;

/* What belongs to 64 KB of the program's memory. */
typedef struct { Slot cells[CELLS][SLOTS]; Sync *syncs[CELLS]; bool foreign; } Leaf;

static Leaf **leaves[1 << 15];
static SRWLOCK stripes[STRIPES], making, arena, naming, ordering, reporting;
static Thread *threads, *owners[THREADS];
static uint32_t slots;
static int numbers;
static struct { uint32_t outer; uintptr_t pc; } *nodes;
static uint32_t *names, named;
static uintptr_t image, image_size;
static bool off;
static _Thread_local Thread *self;
static pthread_t (*own_handle)(void);

/* ---- memory of its own, which the program's heap knows nothing of ---- */

static void *pages(size_t size) {
    void *at = VirtualAlloc(NULL, size, MEM_RESERVE | MEM_COMMIT, PAGE_READWRITE);
    if (at) return at;
    static const char text[] = "ThreadSanitizer: out of memory\n";
    _write(2, text, sizeof text - 1);
    TerminateProcess(GetCurrentProcess(), EXIT_CODE);
    __builtin_trap();
}

static void *spare[24]; /* lists of pieces of 16 << n bytes */

static int piece(size_t size) {
    int n = 0;
    while ((size_t)16 << n < size) n++;
    return n;
}

static void *take(size_t size) {
    static char *from, *to;
    int n = piece(size);
    size = (size_t)16 << n;
    AcquireSRWLockExclusive(&arena);
    void *at = spare[n];
    if (at) {
        spare[n] = *(void **)at;
    } else {
        if ((size_t)(to - from) < size) from = pages(1 << 20), to = from + (1 << 20);
        at = from;
        from += size;
    }
    ReleaseSRWLockExclusive(&arena);
    return memset(at, 0, size);
}

static void give(void *at, size_t size) {
    if (!at) return;
    int n = piece(size);
    AcquireSRWLockExclusive(&arena);
    *(void **)at = spare[n];
    spare[n] = at;
    ReleaseSRWLockExclusive(&arena);
}

/* ---- clocks ---- */

static void widen(Clock *c, uint32_t count) {
    if (count > c->room) {
        uint32_t room = 4;
        while (room < count) room *= 2;
        uint32_t *at = take(room * sizeof *at);
        if (c->count) memcpy(at, c->at, c->count * sizeof *at);
        give(c->at, c->room * sizeof *at);
        c->at = at;
        c->room = room;
    }
    for (; c->count < count; c->count++) c->at[c->count] = 0;
}

static void join(Clock *c, const Clock *other) {
    widen(c, other->count);
    for (uint32_t i = 0; i < other->count; i++)
        if (other->at[i] > c->at[i]) c->at[i] = other->at[i];
}

static void copy(Clock *c, const Clock *other) {
    c->count = 0;
    join(c, other);
}

/* What the thread does from now on is not covered by what it has just released. */
static void tick(Thread *t) { t->epoch = ++t->seen.at[t->slot]; }

/* ---- calls ---- */

static uint32_t name_of(uint32_t outer, uintptr_t pc) {
    size_t i = (size_t)((outer * 0x9E3779B97F4A7C15u ^ pc) * 0xC2B2AE3D27D4EB4Fu >> 43);
    for (int locked = 0;; i = (i + 1) % (NODES * 2)) {
        uint32_t n = __atomic_load_n(&names[i], __ATOMIC_ACQUIRE);
        if (n && (nodes[n].outer != outer || nodes[n].pc != pc)) continue;
        if (!n && !locked++) {
            AcquireSRWLockExclusive(&naming);
            i--; /* somebody may just have named it */
            continue;
        }
        if (!n && named + 1 < NODES) {
            n = ++named;
            nodes[n].outer = outer;
            nodes[n].pc = pc;
            __atomic_store_n(&names[i], n, __ATOMIC_RELEASE);
        }
        if (locked) ReleaseSRWLockExclusive(&naming);
        return n ? n : outer;
    }
}

/* Most functions return before anybody wants to know who called them, so calls get a name only now. */
static uint32_t calls_of(Thread *t) {
    int depth = t->depth < CALLS ? t->depth : CALLS, i = depth;
    while (i && !t->calls[i - 1].node) i--;
    uint32_t node = i ? t->calls[i - 1].node : 0;
    for (; i < depth; i++) node = t->calls[i].node = name_of(node, t->calls[i].pc);
    return node;
}

static bool in_image(uintptr_t pc) { return pc - image < image_size; }

/* A call from the C++ library was caused by a line of the program further out. */
static Where where(Thread *t, uintptr_t pc) {
    if (!in_image(pc)) {
        void *stack[62];
        int n = CaptureStackBackTrace(1, 62, stack, NULL), i = 0;
        while (i < n && in_image((uintptr_t)stack[i])) i++; /* functions of this file */
        while (i < n && !in_image((uintptr_t)stack[i])) i++;
        pc = i < n ? (uintptr_t)stack[i] : 0;
    }
    return (Where){calls_of(t), pc};
}

/* ---- reports ---- */

static char text[1 << 16];
static size_t length;

__attribute__((format(printf, 1, 2))) static void say(const char *format, ...) {
    va_list list;
    va_start(list, format);
    int n = vsnprintf(text + length, sizeof text - length, format, list);
    va_end(list);
    if (n > 0) length = length + (size_t)n < sizeof text ? length + (size_t)n : sizeof text - 1;
}

/* The outermost call is the one of the C runtime or of this file, which says nothing. */
static void say_calls(Where w) {
    static char frames[1 << 14];
    int number = 0;
    uintptr_t pc = w.pc;
    for (uint32_t node = w.calls;; pc = nodes[node].pc, node = nodes[node].outer) {
        if (pc) {
            __sanitizer_symbolize_pc((void *)(pc - 1), "%f %S", frames, sizeof frames - 1);
            for (char *f = frames; *f; f += strlen(f) + 1) say("    #%d %s\n", number++, f);
        }
        if (!node || !nodes[node].outer) break;
    }
    say("\n");
}

static const char *title(const Thread *t) {
    static char name[2][32];
    static int i;
    if (!t->number) return "main thread";
    i = !i;
    snprintf(name[i], sizeof name[i], "thread T%d", t->number);
    return name[i];
}

static void say_maker(const Thread *t) {
    if (!t->number) return;
    bool ended = t->system && WaitForSingleObject(t->system, 0) == WAIT_OBJECT_0;
    say("  Thread T%d (tid=%lu, %s) created by %s at:\n", t->number, t->id, ended ? "finished" : "running", title(t->maker));
    say_calls(t->made);
}

/* Only the first report comes out, and nobody returns from it. */
static void begin(const char *what) {
    self = NULL;
    AcquireSRWLockExclusive(&reporting);
    fflush(NULL);
    _ZN7__ubsan27InitAsStandaloneIfNecessaryEv();
    say("==================\nWARNING: ThreadSanitizer: %s (pid=%lu)\n", what, GetCurrentProcessId());
}

__attribute__((noreturn)) static void end(const char *what, Where w) {
    static char place[4096];
    if (w.pc) __sanitizer_symbolize_pc((void *)(w.pc - 1), "%S in %f", place, sizeof place - 1);
    say("SUMMARY: ThreadSanitizer: %s %s\n==================\n", what, place);
    _write(2, text, (unsigned)length);
    TerminateProcess(GetCurrentProcess(), EXIT_CODE);
    __builtin_trap();
}

static void misuse(Thread *t, const char *what, uintptr_t pc, const Where *other) {
    Where w = where(t, pc);
    begin(what);
    say_calls(w);
    if (other) say("  and:\n"), say_calls(*other);
    end(what, w);
}

/* ---- accesses ---- */

static Leaf *leaf_of(uintptr_t at, bool make) {
    if (at >> 47) return NULL;
    Leaf ***row = &leaves[at >> 32], **rows = __atomic_load_n(row, __ATOMIC_ACQUIRE);
    Leaf *leaf = rows ? __atomic_load_n(&rows[at >> 16 & 0xFFFF], __ATOMIC_ACQUIRE) : NULL;
    if (leaf || !make) return leaf;
    AcquireSRWLockExclusive(&making);
    if (!*row) __atomic_store_n(row, pages(sizeof(Leaf *) << 16), __ATOMIC_RELEASE);
    leaf = (*row)[at >> 16 & 0xFFFF];
    if (!leaf) {
        /* The C++ library looks after its own variables. Headers reach into std::cout, which two threads may use at once. */
        MEMORY_BASIC_INFORMATION info;
        leaf = pages(sizeof *leaf);
        leaf->foreign = VirtualQuery((void *)at, &info, sizeof info) && info.Type == MEM_IMAGE && (uintptr_t)info.AllocationBase != image;
        __atomic_store_n(&(*row)[at >> 16 & 0xFFFF], leaf, __ATOMIC_RELEASE);
    }
    ReleaseSRWLockExclusive(&making);
    return leaf;
}

static SRWLOCK *stripe(uintptr_t at) { return &stripes[(at >> 3 ^ at >> 13) % STRIPES]; }

static uint64_t pack(const Thread *t, unsigned mask, unsigned kind) { return (uint64_t)t->epoch << 32 | t->slot << 16 | mask << 8 | kind; }
static uint32_t epoch_of(uint64_t who) { return (uint32_t)(who >> 32); }
static uint32_t slot_of(uint64_t who) { return who >> 16 & 0xFFFF; }
static unsigned mask_of(uint64_t who) { return who >> 8 & 0xFF; }

static void say_access(const char *before, uint64_t who, uintptr_t at, Where w) {
    const Thread *t = threads;
    while (t->older && (t->slot != slot_of(who) || t->first > epoch_of(who))) t = t->older;
    bool write = who & WRITE, atomic = who & ATOMIC;
    const char *kind = *before ? (write ? "write" : "read") : (write ? "Write" : "Read");
    if (atomic) kind = *before ? (write ? "atomic write" : "atomic read") : (write ? "Atomic write" : "Atomic read");
    unsigned mask = mask_of(who);
    at = (at & ~(uintptr_t)7) + (unsigned)__builtin_ctz(mask);
    say("  %s%s of size %d at 0x%012llx by %s:\n", before, kind, __builtin_popcount(mask), at, title(t));
    say_calls(w);
}

static void race(Thread *t, uint64_t now, uintptr_t pc, uintptr_t at, const Slot *old) {
    Where w = where(t, pc), before = {old->calls, image + old->pc};
    uint64_t then = old->who;
    begin("data race");
    say_access("", now, at, w);
    say_access("Previous ", then, at, before);
    const Thread *other = threads;
    while (other->older && (other->slot != slot_of(then) || other->first > epoch_of(then))) other = other->older;
    say_maker(t);
    say_maker(other);
    end("data race", w);
}

/* An access within eight bytes. */
static void look(Thread *t, uintptr_t at, unsigned mask, unsigned kind, uintptr_t pc) {
    Leaf *leaf = leaf_of(at, true);
    if (!leaf || leaf->foreign) return;
    Slot *cell = leaf->cells[(at & 0xFFFF) / 8];
    uint64_t now = pack(t, mask, kind);
    for (int i = 0; i < SLOTS; i++) {
        uint64_t who = __atomic_load_n(&cell[i].who, __ATOMIC_RELAXED);
        if (who == now || (kind == READ && who == (now | WRITE))) return;
    }

    SRWLOCK *lock = stripe(at);
    AcquireSRWLockExclusive(lock);
    Slot *put = NULL, *done = NULL, *read = NULL;
    for (Slot *s = cell; s < cell + SLOTS; s++) {
        uint64_t who = s->who;
        if (!who) {
            put = s;
            continue;
        }
        uint32_t slot = slot_of(who);
        bool ordered = slot == t->slot || (slot < t->seen.count && t->seen.at[slot] >= epoch_of(who));
        bool harmless = !((who | now) & WRITE) || (who & now & ATOMIC);
        if (!ordered && !harmless && mask_of(who) & mask) race(t, now, pc, at, s);
        /* Whatever races with the old access races with this one too. */
        if (ordered && !(mask_of(who) & ~mask) && (kind & WRITE || !(who & WRITE)) && (!(kind & ATOMIC) || who & ATOMIC)) {
            s->who = 0;
            put = s;
        }
        if (ordered) done = s;
        if (!(who & WRITE)) read = s;
    }
    if (!put) put = done ? done : read ? read : &cell[t->epoch % SLOTS];
    uint32_t calls = calls_of(t);
    __atomic_store_n(&put->who, 0, __ATOMIC_RELAXED);
    put->calls = calls;
    put->pc = (uint32_t)(pc - image);
    __atomic_store_n(&put->who, now, __ATOMIC_RELEASE);
    /* std::mutex has no destructor here. One that is written to without a lock is a new one at the same place. */
    if (kind == WRITE)
        for (Sync *s = leaf->syncs[(at & 0xFFFF) / 8]; s; s = s->next)
            if (!s->owner) s->lock = NULL;
    ReleaseSRWLockExclusive(lock);
}

static void touch(uintptr_t at, size_t size, unsigned kind, uintptr_t pc) {
    Thread *t = self;
    if (!t || off || !size) return;
    unsigned first = at & 7;
    if (first + size <= 8) {
        look(t, at, ((1u << size) - 1) << first, kind, pc);
        return;
    }
    for (uintptr_t cell = at - first, last = at + size; cell < last; cell += 8) {
        unsigned mask = 0xFF;
        if (cell < at) mask &= 0xFFu << first;
        if (last - cell < 8) mask &= (1u << (last - cell)) - 1;
        look(t, cell, mask, kind, pc);
    }
}

static Sync *sync_at(uintptr_t at, bool make) {
    Leaf *leaf = leaf_of(at, make);
    if (!leaf) return NULL;
    Sync **first = &leaf->syncs[(at & 0xFFFF) / 8], *s = *first;
    while (s && s->at != at) s = s->next;
    if (!s && make) {
        s = take(sizeof *s);
        s->at = at;
        s->next = *first;
        *first = s;
    }
    return s;
}

/* This memory begins a new life, and what was done with it before does not count. */
static void forget(uintptr_t at, size_t size) {
    uintptr_t cell = at & ~(uintptr_t)7, last = (at + size + 7) & ~(uintptr_t)7;
    while (cell < last) {
        uintptr_t next = (cell | 0xFFFF) + 1;
        if (next > last) next = last;
        Leaf *leaf = leaf_of(cell, false);
        if (leaf) {
            size_t i = (cell & 0xFFFF) / 8, n = (next - cell) / 8;
            memset(leaf->cells[i], 0, n * sizeof leaf->cells[i]);
            for (; n--; i++) {
                if (!leaf->syncs[i]) continue;
                SRWLOCK *lock = stripe((cell & ~(uintptr_t)0xFFFF) + i * 8);
                AcquireSRWLockExclusive(lock);
                for (Sync *s = leaf->syncs[i], *after; s; s = after) {
                    after = s->next;
                    give(s->clock.at, s->clock.room * sizeof(uint32_t));
                    give(s->readers.at, s->readers.room * sizeof(uint32_t));
                    give(s, sizeof *s);
                }
                leaf->syncs[i] = NULL;
                ReleaseSRWLockExclusive(lock);
            }
        }
        cell = next;
    }
}

/* ---- synchronisation ---- */

static void acquire(const volatile void *at) {
    Thread *t = self;
    if (!t || off) return;
    SRWLOCK *lock = stripe((uintptr_t)at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at((uintptr_t)at, false);
    if (s) join(&t->seen, &s->clock);
    ReleaseSRWLockExclusive(lock);
}

static void release(const volatile void *at) {
    Thread *t = self;
    if (!t || off) return;
    SRWLOCK *lock = stripe((uintptr_t)at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at((uintptr_t)at, true);
    if (s) join(&s->clock, &t->seen);
    ReleaseSRWLockExclusive(lock);
    tick(t);
}

enum { LOAD = 1, STORE = 2 };

static SRWLOCK *atomic_begin(const volatile void *at, size_t size, unsigned kind, uintptr_t pc) {
    if (!self || off) return NULL;
    touch((uintptr_t)at, size, kind | ATOMIC, pc);
    SRWLOCK *lock = stripe((uintptr_t)at);
    AcquireSRWLockExclusive(lock);
    return lock;
}

static void atomic_end(SRWLOCK *lock, const volatile void *at, int does, int order) {
    Thread *t = self;
    if (!lock) return;
    bool acquires = order != __ATOMIC_RELAXED && order != __ATOMIC_RELEASE;
    bool releases = does & STORE && order >= __ATOMIC_RELEASE;
    Sync *s = sync_at((uintptr_t)at, releases || (does & STORE && t->fenced.count));
    if (s && does & LOAD) join(acquires ? &t->seen : &t->loaded, &s->clock);
    if (s && releases) {
        if (does == STORE) s->clock.count = 0;
        join(&s->clock, &t->seen);
    } else if (s && does & STORE) {
        join(&s->clock, &t->fenced);
    }
    ReleaseSRWLockExclusive(lock);
    if (releases) tick(t);
}

static Edge *edge_to(Lock *from, const Lock *to) {
    Edge *e = from->edges;
    while (e && e->to != to) e = e->next;
    return e;
}

/* Finds a way through the graph, and returns its length. */
static int way(Lock *from, const Lock *to, uint32_t visit, Edge **path, int room) {
    if (!room || from->visited == visit) return 0;
    from->visited = visit;
    for (Edge *e = from->edges; e; e = e->next) {
        path[0] = e;
        if (e->to == to) return 1;
        int n = way(e->to, to, visit, path + 1, room - 1);
        if (n) return n + 1;
    }
    return 0;
}

static void circle(const Thread *t, const Lock *held, const Lock *wanted, Where w, Edge **path, int n) {
    begin("lock-order-inversion (potential deadlock)");
    say("  Cycle in lock order graph: M0 (0x%012llx) => M1 (0x%012llx)", held->at, wanted->at);
    for (int i = 0; i < n - 1; i++) say(" => M%d (0x%012llx)", i + 2, path[i]->to->at);
    say(" => M0\n\n  Mutex M1 acquired here while holding mutex M0 in %s:\n", title(t));
    say_calls(w);
    for (int i = 0; i < n; i++) {
        say("  Mutex M%d acquired here while holding mutex M%d in %s:\n", i + 1 < n ? i + 2 : 0, i + 1, title(path[i]->thread));
        say_calls(path[i]->where);
    }
    end("lock-order-inversion (potential deadlock)", w);
}

static Lock *lock_at(uintptr_t at) {
    SRWLOCK *lock = stripe(at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at(at, true);
    if (s && !s->lock) {
        s->lock = take(sizeof *s->lock);
        s->lock->at = at;
    }
    Lock *l = s ? s->lock : NULL;
    ReleaseSRWLockExclusive(lock);
    return l;
}

/* Before a thread waits for a mutex, so that a deadlock is reported and not waited for. */
static void wants(const void *mutex, uintptr_t pc) {
    Thread *t = self;
    uintptr_t at = (uintptr_t)mutex;
    if (!t || off) return;
    SRWLOCK *lock = stripe(at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at(at, false);
    bool mine = s && s->owner == t, again = mine && s->again;
    ReleaseSRWLockExclusive(lock);
    if (again) return;
    if (mine) misuse(t, "double lock of a mutex", pc, NULL);
    if (!t->holds) return;
    Lock *wanted = lock_at(at);
    for (int i = 0; wanted && i < t->holds; i++) {
        static uint32_t visit;
        Edge *path[16];
        Lock *held = lock_at(t->held[i]);
        if (!held || held == wanted) continue;
        AcquireSRWLockExclusive(&ordering);
        if (!edge_to(held, wanted)) {
            Where w = where(t, pc);
            int n = way(wanted, held, ++visit, path, 16);
            if (n) circle(t, held, wanted, w, path, n);
            Edge *e = take(sizeof *e);
            *e = (Edge){held->edges, wanted, w, t};
            held->edges = e;
        }
        ReleaseSRWLockExclusive(&ordering);
    }
}

static void got(const void *mutex, bool shared, bool again, uintptr_t pc) {
    Thread *t = self;
    uintptr_t at = (uintptr_t)mutex;
    if (!t || off) return;
    SRWLOCK *lock = stripe(at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at(at, true);
    if (s && s->owner == t && !shared) {
        s->depth++;
    } else if (s) {
        join(&t->seen, &s->clock);
        if (!shared) {
            join(&t->seen, &s->readers);
            s->owner = t;
            s->depth = 1;
            s->again |= again;
            if (in_image(pc)) s->where = where(t, pc);
        }
        if (t->holds < HELD) t->held[t->holds++] = at;
    }
    ReleaseSRWLockExclusive(lock);
}

enum { ONE_LEVEL, ALL_LEVELS };

/* Returns how many times it was locked. */
static int gives(const void *mutex, bool may_be_shared, int levels, uintptr_t pc) {
    Thread *t = self;
    uintptr_t at = (uintptr_t)mutex;
    int depth = 0;
    if (!t || off) return 0;
    SRWLOCK *lock = stripe(at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at(at, true);
    if (s && s->owner != t && !may_be_shared) misuse(t, "unlock of an unlocked mutex (or by a wrong thread)", pc, NULL);
    if (s && s->owner == t) {
        depth = s->depth;
        s->depth = levels == ALL_LEVELS ? 0 : depth - 1;
        if (!s->depth) {
            s->owner = NULL;
            copy(&s->clock, &t->seen);
        }
    } else if (s) {
        join(&s->readers, &t->seen);
    }
    if (s && (!s->owner || s->owner != t)) {
        int i = t->holds;
        while (i && t->held[i - 1] != at) i--;
        if (i) {
            memmove(&t->held[i - 1], &t->held[i], (size_t)(t->holds - i) * sizeof *t->held);
            t->holds--;
        }
    }
    ReleaseSRWLockExclusive(lock);
    tick(t);
    return depth;
}

static void got_back(const void *mutex, int depth, uintptr_t pc) {
    while (depth--) got(mutex, false, false, pc);
}

static void ends(const void *mutex, uintptr_t pc) {
    Thread *t = self;
    uintptr_t at = (uintptr_t)mutex;
    if (!t || off) return;
    SRWLOCK *lock = stripe(at);
    AcquireSRWLockExclusive(lock);
    Sync *s = sync_at(at, false);
    if (s && s->owner) misuse(t, "destroy of a locked mutex", pc, &s->where);
    if (s) s->lock = NULL, s->again = false;
    ReleaseSRWLockExclusive(lock);
}

/* ---- threads ---- */

static Thread *new_thread(Thread *maker, uintptr_t pc) {
    Where made = maker ? where(maker, pc) : (Where){0};
    AcquireSRWLockExclusive(&making);
    uint32_t slot = slots;
    for (uint32_t i = 0; slots >= FRESH_THREADS && i < slots; i++) {
        Thread *o = owners[i];
        bool ended = o->system ? WaitForSingleObject(o->system, 0) == WAIT_OBJECT_0 : o->failed;
        if (ended && (slot == slots || o->number < owners[slot]->number)) slot = i;
    }
    if (slot == THREADS) { /* without all threads, right programs would look wrong */
        off = true;
        ReleaseSRWLockExclusive(&making);
        return NULL;
    }
    Thread *t = take(sizeof *t), *before = owners[slot];
    if (slot == slots) slots++;
    t->calls = before ? before->calls : pages(CALLS * sizeof *t->calls);
    if (before) before->calls = NULL;
    t->slot = slot;
    t->first = t->epoch = before ? before->epoch + 1 : 1;
    t->number = numbers++;
    t->maker = maker;
    t->made = made;
    if (maker) copy(&t->seen, &maker->seen);
    widen(&t->seen, slot + 1);
    t->seen.at[slot] = t->epoch;
    t->older = threads;
    threads = owners[slot] = t;
    ReleaseSRWLockExclusive(&making);
    if (maker) tick(maker);
    return t;
}

/* The stack and the thread's own variables lie where those of an ended thread may have been. */
static void start(Thread *t) {
    ULONG_PTR low, high;
    GetCurrentThreadStackLimits(&low, &high);
    forget(low, high - low);
    void **blocks = (void **)__readgsqword(0x58);
    forget((uintptr_t)blocks[_tls_index], _tls_used.EndAddressOfRawData - _tls_used.StartAddressOfRawData + _tls_used.SizeOfZeroFill);
    t->id = GetCurrentThreadId();
    __atomic_store_n(&t->system, OpenThread(SYNCHRONIZE, FALSE, t->id), __ATOMIC_RELEASE);
    self = t;
}

static void *start_posix(void *thread) {
    Thread *t = thread;
    start(t);
    t->handle = own_handle(); /* whoever started it may not have got so far yet */
    return t->run.posix(t->argument);
}

static unsigned __stdcall start_windows(void *thread) {
    Thread *t = thread;
    start(t);
    return t->run.windows(t->argument);
}

static Thread *thread_with(uintptr_t handle) {
    AcquireSRWLockExclusive(&making);
    Thread *t = threads;
    while (t && t->handle != handle) t = t->older;
    ReleaseSRWLockExclusive(&making);
    return t;
}

static void joined(Thread *t) {
    if (!self || off || !t) return;
    join(&self->seen, &t->seen);
    t->settled = true;
}

/* ---- what the program and the C++ library call instead ---- */

#define HOOK(result, name, ...)                \
    static result (*real_##name)(__VA_ARGS__); \
    static result my_##name(__VA_ARGS__)

HOOK(void *, malloc, size_t size) {
    void *at = real_malloc(size);
    if (at) forget((uintptr_t)at, size);
    return at;
}

HOOK(void *, calloc, size_t count, size_t size) {
    void *at = real_calloc(count, size);
    if (at) forget((uintptr_t)at, count * size);
    return at;
}

HOOK(void *, realloc, void *old, size_t size) {
    if (old) forget((uintptr_t)old, _msize(old));
    void *at = real_realloc(old, size);
    if (at) forget((uintptr_t)at, size);
    return at;
}

HOOK(void, free, void *at) {
    if (at) forget((uintptr_t)at, _msize(at));
    real_free(at);
}

HOOK(void *, _aligned_malloc, size_t size, size_t alignment) {
    void *at = real__aligned_malloc(size, alignment);
    if (at) forget((uintptr_t)at, size);
    return at;
}

HOOK(int, pthread_create, pthread_t *handle, const pthread_attr_t *attributes, void *(*run)(void *), void *argument) {
    Thread *t = self && !off ? new_thread(self, HERE) : NULL;
    if (!t) return real_pthread_create(handle, attributes, run, argument);
    t->run.posix = run;
    t->argument = argument;
    t->posix = true;
    t->settled = attributes && attributes->p_state & PTHREAD_CREATE_DETACHED;
    int error = real_pthread_create(handle, attributes, start_posix, t);
    if (error) t->failed = true;
    else t->handle = *handle;
    return error;
}

HOOK(int, pthread_join, pthread_t handle, void **result) {
    Thread *t = thread_with(handle);
    int error = real_pthread_join(handle, result);
    if (!error) joined(t);
    return error;
}

HOOK(int, pthread_detach, pthread_t handle) {
    Thread *t = thread_with(handle);
    if (t) t->settled = true;
    return real_pthread_detach(handle);
}

HOOK(uintptr_t, _beginthreadex, void *security, unsigned stack, unsigned(__stdcall *run)(void *), void *argument, unsigned flags,
     unsigned *id) {
    Thread *t = self && !off ? new_thread(self, HERE) : NULL;
    if (!t) return real__beginthreadex(security, stack, run, argument, flags, id);
    t->run.windows = run;
    t->argument = argument;
    uintptr_t handle = real__beginthreadex(security, stack, start_windows, t, flags, id);
    if (!handle) t->failed = true;
    t->handle = handle;
    return handle;
}

HOOK(DWORD, WaitForSingleObjectEx, HANDLE handle, DWORD time, BOOL alertable) {
    DWORD result = real_WaitForSingleObjectEx(handle, time, alertable);
    if (result == WAIT_OBJECT_0) joined(thread_with((uintptr_t)handle));
    return result;
}

/* Locking it twice is no mistake. */
static bool lasting(const pthread_mutex_t *m) {
    return *m == PTHREAD_RECURSIVE_MUTEX_INITIALIZER || *m == PTHREAD_ERRORCHECK_MUTEX_INITIALIZER;
}

HOOK(int, pthread_mutex_init, pthread_mutex_t *m, const pthread_mutexattr_t *attributes) {
    int error = real_pthread_mutex_init(m, attributes);
    Thread *t = self;
    if (error || !t || off) return error;
    forget((uintptr_t)m, sizeof *m);
    if (attributes && *attributes & (PTHREAD_MUTEX_RECURSIVE | PTHREAD_MUTEX_ERRORCHECK)) {
        SRWLOCK *lock = stripe((uintptr_t)m);
        AcquireSRWLockExclusive(lock);
        Sync *s = sync_at((uintptr_t)m, true);
        if (s) s->again = true;
        ReleaseSRWLockExclusive(lock);
    }
    return error;
}

HOOK(int, pthread_mutex_destroy, pthread_mutex_t *m) {
    ends(m, HERE);
    return real_pthread_mutex_destroy(m);
}

HOOK(int, pthread_mutex_lock, pthread_mutex_t *m) {
    bool again = lasting(m);
    wants(m, HERE);
    int error = real_pthread_mutex_lock(m);
    if (!error) got(m, false, again, HERE);
    return error;
}

HOOK(int, pthread_mutex_trylock, pthread_mutex_t *m) {
    bool again = lasting(m);
    int error = real_pthread_mutex_trylock(m);
    if (!error) got(m, false, again, HERE);
    return error;
}

HOOK(int, pthread_mutex_timedlock64, pthread_mutex_t *m, const struct _timespec64 *until) {
    bool again = lasting(m);
    int error = real_pthread_mutex_timedlock64(m, until);
    if (!error) got(m, false, again, HERE);
    return error;
}

HOOK(int, pthread_mutex_unlock, pthread_mutex_t *m) {
    gives(m, false, ONE_LEVEL, HERE);
    return real_pthread_mutex_unlock(m);
}

HOOK(int, pthread_cond_wait, pthread_cond_t *c, pthread_mutex_t *m) {
    int depth = gives(m, false, ALL_LEVELS, HERE);
    int error = real_pthread_cond_wait(c, m);
    got_back(m, depth, HERE);
    return error;
}

HOOK(int, pthread_cond_timedwait64, pthread_cond_t *c, pthread_mutex_t *m, const struct _timespec64 *until) {
    int depth = gives(m, false, ALL_LEVELS, HERE);
    int error = real_pthread_cond_timedwait64(c, m, until);
    got_back(m, depth, HERE);
    return error;
}

HOOK(int, pthread_rwlock_rdlock, pthread_rwlock_t *l) {
    wants(l, HERE);
    int error = real_pthread_rwlock_rdlock(l);
    if (!error) got(l, true, false, HERE);
    return error;
}

HOOK(int, pthread_rwlock_tryrdlock, pthread_rwlock_t *l) {
    int error = real_pthread_rwlock_tryrdlock(l);
    if (!error) got(l, true, false, HERE);
    return error;
}

HOOK(int, pthread_rwlock_timedrdlock64, pthread_rwlock_t *l, const struct _timespec64 *until) {
    int error = real_pthread_rwlock_timedrdlock64(l, until);
    if (!error) got(l, true, false, HERE);
    return error;
}

HOOK(int, pthread_rwlock_wrlock, pthread_rwlock_t *l) {
    wants(l, HERE);
    int error = real_pthread_rwlock_wrlock(l);
    if (!error) got(l, false, false, HERE);
    return error;
}

HOOK(int, pthread_rwlock_trywrlock, pthread_rwlock_t *l) {
    int error = real_pthread_rwlock_trywrlock(l);
    if (!error) got(l, false, false, HERE);
    return error;
}

HOOK(int, pthread_rwlock_timedwrlock64, pthread_rwlock_t *l, const struct _timespec64 *until) {
    int error = real_pthread_rwlock_timedwrlock64(l, until);
    if (!error) got(l, false, false, HERE);
    return error;
}

HOOK(int, pthread_rwlock_unlock, pthread_rwlock_t *l) {
    gives(l, true, ONE_LEVEL, HERE);
    return real_pthread_rwlock_unlock(l);
}

HOOK(int, pthread_rwlock_destroy, pthread_rwlock_t *l) {
    ends(l, HERE);
    return real_pthread_rwlock_destroy(l);
}

HOOK(int, pthread_spin_lock, pthread_spinlock_t *l) {
    wants(l, HERE);
    int error = real_pthread_spin_lock(l);
    if (!error) got(l, false, false, HERE);
    return error;
}

HOOK(int, pthread_spin_trylock, pthread_spinlock_t *l) {
    int error = real_pthread_spin_trylock(l);
    if (!error) got(l, false, false, HERE);
    return error;
}

HOOK(int, pthread_spin_unlock, pthread_spinlock_t *l) {
    gives(l, false, ONE_LEVEL, HERE);
    return real_pthread_spin_unlock(l);
}

static void once_posix(void) {
    Thread *t = self;
    void *flag = t->flag;
    t->once();
    release(flag);
}

HOOK(int, pthread_once, pthread_once_t *flag, void (*run)(void)) {
    Thread *t = self;
    if (!t) return real_pthread_once(flag, run);
    void (*once)(void) = t->once;
    void *outer = t->flag;
    t->once = run;
    t->flag = flag;
    int error = real_pthread_once(flag, once_posix);
    t->once = once;
    t->flag = outer;
    acquire(flag);
    return error;
}

HOOK(int, pthread_barrier_wait, pthread_barrier_t *b) {
    release(b);
    int result = real_pthread_barrier_wait(b);
    acquire(b);
    return result;
}

HOOK(int, sem_post, sem_t *s) {
    release(s);
    return real_sem_post(s);
}

HOOK(int, sem_post_multiple, sem_t *s, int count) {
    release(s);
    return real_sem_post_multiple(s, count);
}

HOOK(int, sem_wait, sem_t *s) {
    int error = real_sem_wait(s);
    if (!error) acquire(s);
    return error;
}

HOOK(int, sem_trywait, sem_t *s) {
    int error = real_sem_trywait(s);
    if (!error) acquire(s);
    return error;
}

HOOK(int, sem_timedwait64, sem_t *s, const struct _timespec64 *until) {
    int error = real_sem_timedwait64(s, until);
    if (!error) acquire(s);
    return error;
}

/* std::mutex, std::condition_variable and what is built from them */
HOOK(void, AcquireSRWLockExclusive, SRWLOCK *l) {
    wants(l, HERE);
    real_AcquireSRWLockExclusive(l);
    got(l, false, false, HERE);
}

HOOK(BOOLEAN, TryAcquireSRWLockExclusive, SRWLOCK *l) {
    BOOLEAN ok = real_TryAcquireSRWLockExclusive(l);
    if (ok) got(l, false, false, HERE);
    return ok;
}

HOOK(void, ReleaseSRWLockExclusive, SRWLOCK *l) {
    gives(l, false, ONE_LEVEL, HERE);
    real_ReleaseSRWLockExclusive(l);
}

HOOK(BOOL, SleepConditionVariableSRW, CONDITION_VARIABLE *c, SRWLOCK *l, DWORD time, ULONG flags) {
    int depth = gives(l, false, ALL_LEVELS, HERE);
    BOOL ok = real_SleepConditionVariableSRW(c, l, time, flags);
    DWORD error = GetLastError();
    got_back(l, depth, HERE);
    SetLastError(error);
    return ok;
}

/* std::recursive_mutex */
HOOK(void, EnterCriticalSection, CRITICAL_SECTION *l) {
    wants(l, HERE);
    real_EnterCriticalSection(l);
    got(l, false, true, HERE);
}

HOOK(BOOL, TryEnterCriticalSection, CRITICAL_SECTION *l) {
    BOOL ok = real_TryEnterCriticalSection(l);
    if (ok) got(l, false, true, HERE);
    return ok;
}

HOOK(void, LeaveCriticalSection, CRITICAL_SECTION *l) {
    gives(l, false, ONE_LEVEL, HERE);
    real_LeaveCriticalSection(l);
}

HOOK(void, DeleteCriticalSection, CRITICAL_SECTION *l) {
    ends(l, HERE);
    real_DeleteCriticalSection(l);
}

/* The library does the following with atomic variables of its own, where no instrumentation sees them. */
HOOK(int, __cxa_guard_acquire, uint64_t *guard) {
    int first = real___cxa_guard_acquire(guard);
    acquire(guard);
    return first;
}

HOOK(void, __cxa_guard_release, uint64_t *guard) {
    release(guard);
    real___cxa_guard_release(guard);
}

typedef struct { void (*run)(void *); void *argument; volatile void *flag; } Once;

static void once_cxx(void *once) {
    Once *o = once;
    o->run(o->argument);
    release(o->flag);
}

HOOK(void, _ZNSt3__111__call_onceERVmPvPFvS2_E, volatile void *flag, void *argument, void (*run)(void *)) {
    Once once = {run, argument, flag};
    real__ZNSt3__111__call_onceERVmPvPFvS2_E(flag, &once, once_cxx);
    acquire(flag);
}

/* std::barrier. Who arrives last goes on with what all the others have done. */
HOOK(bool, _ZNSt3__131__arrive_barrier_algorithm_baseEPNS_24__barrier_algorithm_baseEh, void *barrier, unsigned char phase) {
    release(barrier);
    bool last = real__ZNSt3__131__arrive_barrier_algorithm_baseEPNS_24__barrier_algorithm_baseEh(barrier, phase);
    if (last) acquire(barrier);
    return last;
}

/* The weak count of a shared_ptr. The last one frees the block, after all the others are done with it. */
HOOK(void, _ZNSt3__119__shared_weak_count14__release_weakEv, void *count) {
    static SRWLOCK one;
    AcquireSRWLockExclusive(&one);
    acquire(count);
    release(count);
    real__ZNSt3__119__shared_weak_count14__release_weakEv(count);
    ReleaseSRWLockExclusive(&one);
}

HOOK(void *, _ZNSt3__119__shared_weak_count4lockEv, void *count) {
    void *locked = real__ZNSt3__119__shared_weak_count4lockEv(count);
    if (locked) acquire(count);
    return locked;
}

typedef struct { const char *name; void *ours; void **real; } Hook;
#define ENTRY(name) {#name, (void *)my_##name, (void **)&real_##name}

static const Hook for_program[] = {
    ENTRY(malloc), ENTRY(calloc), ENTRY(realloc), ENTRY(free), ENTRY(_aligned_malloc),
    ENTRY(pthread_create), ENTRY(pthread_join), ENTRY(pthread_detach), ENTRY(pthread_once),
    ENTRY(pthread_mutex_init), ENTRY(pthread_mutex_destroy), ENTRY(pthread_mutex_lock), ENTRY(pthread_mutex_trylock),
    ENTRY(pthread_mutex_timedlock64), ENTRY(pthread_mutex_unlock), ENTRY(pthread_cond_wait), ENTRY(pthread_cond_timedwait64),
    ENTRY(pthread_rwlock_rdlock), ENTRY(pthread_rwlock_tryrdlock), ENTRY(pthread_rwlock_timedrdlock64), ENTRY(pthread_rwlock_wrlock),
    ENTRY(pthread_rwlock_trywrlock), ENTRY(pthread_rwlock_timedwrlock64), ENTRY(pthread_rwlock_unlock), ENTRY(pthread_rwlock_destroy),
    ENTRY(pthread_spin_lock), ENTRY(pthread_spin_trylock), ENTRY(pthread_spin_unlock), ENTRY(pthread_barrier_wait),
    ENTRY(sem_post), ENTRY(sem_post_multiple), ENTRY(sem_wait), ENTRY(sem_trywait), ENTRY(sem_timedwait64),
    ENTRY(__cxa_guard_acquire), ENTRY(__cxa_guard_release), ENTRY(_ZNSt3__111__call_onceERVmPvPFvS2_E),
    ENTRY(_ZNSt3__131__arrive_barrier_algorithm_baseEPNS_24__barrier_algorithm_baseEh),
    ENTRY(_ZNSt3__119__shared_weak_count14__release_weakEv), ENTRY(_ZNSt3__119__shared_weak_count4lockEv),
    {0},
};

static const Hook for_library[] = {
    ENTRY(malloc), ENTRY(calloc), ENTRY(realloc), ENTRY(free), ENTRY(_aligned_malloc),
    ENTRY(_beginthreadex), ENTRY(WaitForSingleObjectEx),
    ENTRY(AcquireSRWLockExclusive), ENTRY(TryAcquireSRWLockExclusive), ENTRY(ReleaseSRWLockExclusive), ENTRY(SleepConditionVariableSRW),
    ENTRY(EnterCriticalSection), ENTRY(TryEnterCriticalSection), ENTRY(LeaveCriticalSection), ENTRY(DeleteCriticalSection),
    {0},
};

static IMAGE_NT_HEADERS *headers(uintptr_t module) { return (void *)(module + (uintptr_t)((IMAGE_DOS_HEADER *)module)->e_lfanew); }

/* Every call into another module goes through a table of addresses, in which this puts ours. */
static void redirect(uintptr_t module, const Hook *hooks) {
    IMAGE_DATA_DIRECTORY *imports = &headers(module)->OptionalHeader.DataDirectory[IMAGE_DIRECTORY_ENTRY_IMPORT];
    if (!module || !imports->Size) return;
    for (IMAGE_IMPORT_DESCRIPTOR *from = (void *)(module + imports->VirtualAddress); from->Name; from++) {
        if (!from->OriginalFirstThunk) continue;
        IMAGE_THUNK_DATA *name = (void *)(module + from->OriginalFirstThunk), *address = (void *)(module + from->FirstThunk);
        for (; name->u1.AddressOfData; name++, address++) {
            if (IMAGE_SNAP_BY_ORDINAL(name->u1.Ordinal)) continue;
            const char *called = ((IMAGE_IMPORT_BY_NAME *)(module + name->u1.AddressOfData))->Name;
            const Hook *h = hooks;
            while (h->name && strcmp(h->name, called)) h++;
            DWORD before;
            if (!h->name || !VirtualProtect(address, sizeof *address, PAGE_READWRITE, &before)) continue;
            *h->real = (void *)address->u1.Function;
            address->u1.Function = (uintptr_t)h->ours;
            VirtualProtect(address, sizeof *address, before, &before);
        }
    }
}

static void look_for_leaks(void) {
    Thread *t = threads, *lost = NULL;
    if (!self || off) return;
    for (; t; t = t->older)
        if (t->posix && !t->settled && t->system && WaitForSingleObject(t->system, 0) == WAIT_OBJECT_0) lost = t;
    if (!lost) return;
    begin("thread leak");
    say_maker(lost);
    end("thread leak", lost->made);
}

/* ---- what the compiler calls ---- */

void __tsan_init(void) {
    if (threads) return;
    image = (uintptr_t)&__ImageBase;
    image_size = headers(image)->OptionalHeader.SizeOfImage;
    nodes = pages(NODES * sizeof *nodes);
    names = pages(NODES * 2 * sizeof *names);
    Thread *t = new_thread(NULL, 0);
    t->id = GetCurrentThreadId();
    t->system = OpenThread(SYNCHRONIZE, FALSE, t->id);
    self = t;
    HMODULE posix = GetModuleHandleA("libwinpthread-1.dll");
    if (posix) own_handle = (pthread_t (*)(void))(void *)GetProcAddress(posix, "pthread_self");
    redirect(image, for_program);
    HMODULE library = GetModuleHandleA("libc++.dll");
    if (library) redirect((uintptr_t)library, for_library);
    atexit(look_for_leaks);
}

/* The compiler has a clean-up in every function, for exceptions that pass through. It asks for a name that only other systems have. */
extern EXCEPTION_DISPOSITION __gcc_personality_seh0(EXCEPTION_RECORD *, void *, CONTEXT *, DISPATCHER_CONTEXT *);
EXCEPTION_DISPOSITION __gcc_personality_v0(EXCEPTION_RECORD *exception, void *frame, CONTEXT *context, DISPATCHER_CONTEXT *dispatch) {
    return __gcc_personality_seh0(exception, frame, context, dispatch);
}

void __tsan_func_entry(void *pc) {
    Thread *t = self;
    if (!t) return;
    if (t->depth < CALLS) t->calls[t->depth] = (Call){(uintptr_t)pc, 0};
    t->depth++;
}

void __tsan_func_exit(void) {
    Thread *t = self;
    if (t && t->depth) t->depth--;
}

#define ACCESS(name, size, kind) \
    void __tsan_##name(void *at) { touch((uintptr_t)at, size, kind, HERE); }
#define ACCESSES(size)                         \
    ACCESS(read##size, size, READ)             \
    ACCESS(write##size, size, WRITE)           \
    ACCESS(read_write##size, size, WRITE)      \
    ACCESS(unaligned_read##size, size, READ)   \
    ACCESS(unaligned_write##size, size, WRITE) \
    ACCESS(unaligned_read_write##size, size, WRITE)
ACCESSES(1)
ACCESSES(2)
ACCESSES(4)
ACCESSES(8)
ACCESSES(16)
ACCESS(vptr_read, 8, READ)

void __tsan_read_range(void *at, size_t size) { touch((uintptr_t)at, size, READ, HERE); }
void __tsan_write_range(void *at, size_t size) { touch((uintptr_t)at, size, WRITE, HERE); }

/* Every destructor sets the table of its class again, mostly to what it is. */
void __tsan_vptr_update(void **at, void *to) {
    if (*at != to) touch((uintptr_t)at, sizeof *at, WRITE, HERE);
}

/* The work comes first here, so that a wrong size ends the program and not in a long search. */
void *__tsan_memcpy(void *to, const void *from, size_t size) {
    memmove(to, from, size);
    touch((uintptr_t)from, size, READ, HERE);
    touch((uintptr_t)to, size, WRITE, HERE);
    return to;
}

void *__tsan_memmove(void *to, const void *from, size_t size) {
    memmove(to, from, size);
    touch((uintptr_t)from, size, READ, HERE);
    touch((uintptr_t)to, size, WRITE, HERE);
    return to;
}

void *__tsan_memset(void *to, int byte, size_t size) {
    memset(to, byte, size);
    touch((uintptr_t)to, size, WRITE, HERE);
    return to;
}

#define CHANGE(bits, name)                                                                   \
    uint##bits##_t __tsan_atomic##bits##_##name(volatile uint##bits##_t *at, uint##bits##_t value, int order) { \
        SRWLOCK *lock = atomic_begin(at, sizeof *at, WRITE, HERE);                           \
        uint##bits##_t old = __atomic_##name(at, value, __ATOMIC_SEQ_CST);                   \
        atomic_end(lock, at, LOAD | STORE, order);                                           \
        return old;                                                                          \
    }

#define __atomic_exchange(at, value, order) __atomic_exchange_n(at, value, order)

#define ATOMICS(bits)                                                                                                   \
    uint##bits##_t __tsan_atomic##bits##_load(const volatile uint##bits##_t *at, int order) {                           \
        SRWLOCK *lock = atomic_begin(at, sizeof *at, READ, HERE);                                                       \
        uint##bits##_t value = __atomic_load_n(at, __ATOMIC_SEQ_CST);                                                   \
        atomic_end(lock, at, LOAD, order);                                                                              \
        return value;                                                                                                   \
    }                                                                                                                   \
    void __tsan_atomic##bits##_store(volatile uint##bits##_t *at, uint##bits##_t value, int order) {                    \
        SRWLOCK *lock = atomic_begin(at, sizeof *at, WRITE, HERE);                                                      \
        __atomic_store_n(at, value, __ATOMIC_SEQ_CST);                                                                  \
        atomic_end(lock, at, STORE, order);                                                                             \
    }                                                                                                                   \
    uint##bits##_t __tsan_atomic##bits##_compare_exchange_val(volatile uint##bits##_t *at, uint##bits##_t expected,     \
                                                              uint##bits##_t value, int order, int failed) {            \
        SRWLOCK *lock = atomic_begin(at, sizeof *at, WRITE, HERE);                                                      \
        bool ok = __atomic_compare_exchange_n(at, &expected, value, false, __ATOMIC_SEQ_CST, __ATOMIC_SEQ_CST);         \
        atomic_end(lock, at, ok ? LOAD | STORE : LOAD, ok ? order : failed);                                            \
        return expected;                                                                                                \
    }                                                                                                                   \
    CHANGE(bits, exchange)                                                                                              \
    CHANGE(bits, fetch_add)                                                                                             \
    CHANGE(bits, fetch_sub)                                                                                             \
    CHANGE(bits, fetch_and)                                                                                             \
    CHANGE(bits, fetch_or)                                                                                              \
    CHANGE(bits, fetch_xor)                                                                                             \
    CHANGE(bits, fetch_nand)

ATOMICS(8)
ATOMICS(16)
ATOMICS(32)
ATOMICS(64)

/* Sixteen bytes come and go in two registers, which C does not do here. The bridge lays the arguments side by side on the stack, and
 * takes the result from the first two of them. */
typedef unsigned __int128 Wide;

#define BRIDGE(name)                               \
    __asm__(".globl __tsan_atomic128_" #name "\n" \
            "__tsan_atomic128_" #name ":\n"       \
            "movq %rcx, 8(%rsp)\n"                \
            "movq %rdx, 16(%rsp)\n"               \
            "movq %r8, 24(%rsp)\n"                \
            "movq %r9, 32(%rsp)\n"                \
            "leaq 8(%rsp), %rcx\n"                \
            "movq (%rsp), %rdx\n"                 \
            "subq $40, %rsp\n"                    \
            "callq wide_" #name "\n"              \
            "addq $40, %rsp\n"                    \
            "movq 8(%rsp), %rax\n"                \
            "movq 16(%rsp), %rdx\n"               \
            "retq\n")
BRIDGE(load);
BRIDGE(exchange);
BRIDGE(compare_exchange_val);

static Wide wide(const uint64_t *halves) { return (Wide)halves[1] << 64 | halves[0]; }

static void answer(uint64_t *arguments, Wide value) {
    arguments[0] = (uint64_t)value;
    arguments[1] = (uint64_t)(value >> 64);
}

__attribute__((used)) static void wide_load(uint64_t *arguments, uintptr_t pc) __asm__("wide_load");
static void wide_load(uint64_t *arguments, uintptr_t pc) {
    volatile Wide *at = (volatile Wide *)arguments[0];
    int order = (int)arguments[1];
    SRWLOCK *lock = atomic_begin(at, sizeof *at, READ, pc);
    answer(arguments, __atomic_load_n(at, __ATOMIC_SEQ_CST));
    atomic_end(lock, at, LOAD, order);
}

__attribute__((used)) static void wide_exchange(uint64_t *arguments, uintptr_t pc) __asm__("wide_exchange");
static void wide_exchange(uint64_t *arguments, uintptr_t pc) {
    volatile Wide *at = (volatile Wide *)arguments[0];
    int order = (int)arguments[3];
    SRWLOCK *lock = atomic_begin(at, sizeof *at, WRITE, pc);
    answer(arguments, __atomic_exchange_n(at, wide(&arguments[1]), __ATOMIC_SEQ_CST));
    atomic_end(lock, at, LOAD | STORE, order);
}

__attribute__((used)) static void wide_compare(uint64_t *arguments, uintptr_t pc) __asm__("wide_compare_exchange_val");
static void wide_compare(uint64_t *arguments, uintptr_t pc) {
    volatile Wide *at = (volatile Wide *)arguments[0];
    Wide expected = wide(&arguments[1]);
    int order = (int)arguments[5], failed = (int)arguments[6];
    SRWLOCK *lock = atomic_begin(at, sizeof *at, WRITE, pc);
    bool ok = __atomic_compare_exchange_n(at, &expected, wide(&arguments[3]), false, __ATOMIC_SEQ_CST, __ATOMIC_SEQ_CST);
    answer(arguments, expected);
    atomic_end(lock, at, ok ? LOAD | STORE : LOAD, ok ? order : failed);
}

void __tsan_atomic128_store(volatile Wide *at, uint64_t low, uint64_t high, int order) {
    SRWLOCK *lock = atomic_begin(at, sizeof *at, WRITE, HERE);
    __atomic_store_n(at, (Wide)high << 64 | low, __ATOMIC_SEQ_CST);
    atomic_end(lock, at, STORE, order);
}

void __tsan_atomic_signal_fence(int order) { (void)order; }

void __tsan_atomic_thread_fence(int order) {
    Thread *t = self;
    __atomic_thread_fence(__ATOMIC_SEQ_CST);
    if (!t || off || order == __ATOMIC_RELAXED) return;
    if (order != __ATOMIC_RELEASE) join(&t->seen, &t->loaded);
    if (order >= __ATOMIC_RELEASE) {
        copy(&t->fenced, &t->seen);
        tick(t);
    }
}
