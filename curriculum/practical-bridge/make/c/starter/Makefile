# TODO: compile each .c file into its own .o file, and only when it is needed.

app: main.c wind.c report.c rebuild.c wind.h report.h rebuild.h
	gcc -Wall -Wextra main.c wind.c report.c rebuild.c -o app -lm
