#include <stdio.h>
#include <stdlib.h>
static _Thread_local char *buf;
int main(void) { buf = malloc(100); buf[0] = 1; printf("%d\n", buf[0]); }
