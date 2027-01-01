#ifndef SERVER_H
#define SERVER_H

// Reads one request from the browser and answers it. The caller closes the connection.
void handle_request(int browser);

#endif
