#include <stdio.h>
#include <stdlib.h>
static void go(int n, int *p) { if (n == 0) { printf("%d\n", p[0]); exit(0); } go(n - 1, p); printf("x"); }
int main(void) { int *p = malloc(8); p[0] = 5; go(300, p); free(p); }
