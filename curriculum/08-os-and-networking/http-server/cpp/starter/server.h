#pragma once

// Answers the requests of browsers.
class WebServer {
public:
    // Reads one request from the browser and answers it. The caller closes the connection.
    void handle(int browser);

private:
    int visits_ = 0;
};
