CC     = gcc
CFLAGS = -Wall -Wextra -g -MMD -DVERSION=2
OBJ    = main.o wind.o report.o rebuild.o

app: $(OBJ)
	$(CC) $^ -o $@ -lm

%.o: %.c
	$(CC) $(CFLAGS) -c $< -o $@

-include $(OBJ:.o=.d)

.PHONY: clean
clean:
	rm -f app $(OBJ) $(OBJ:.o=.d)
