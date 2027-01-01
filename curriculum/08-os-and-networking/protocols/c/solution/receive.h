#ifndef RECEIVE_H
#define RECEIVE_H

// Reads messages from fd until the stream ends or a message is wrong, and prints them.
void receive_messages(int fd);

#endif
