#include <cstdio>
struct S { int a; ~S() { a = 0; } }; static S *arr = new S[3]; struct A { virtual ~A() = default; int a = 1; }; struct B { virtual ~B() = default; int b = 2; }; struct C : A, B {}; static B *b = new C; int main() { printf("%d\n", b->b + (arr != nullptr)); }
