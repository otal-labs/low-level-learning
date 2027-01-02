#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
typedef struct { size_t n; } H; static int *v; static uintptr_t tag; static char *next;
int main(void) { H *h = malloc(sizeof *h + 40); h->n = 10; v = (int *)(h + 1); v[0] = 3; tag = (uintptr_t)malloc(16) | 1; next = (char *)malloc(64) + 24; printf("%d %d\n", v[0], (int)(tag & 1)); }
