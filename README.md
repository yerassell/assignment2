# Assignment 2 – Concurrent Web Server

An HTTP server written with the Go standard library only.

## How to run

    go run .

Listens on `:8080`. Ctrl+C triggers graceful shutdown and exit code 0.

## curl session

    $ curl -i -X POST localhost:8080/data -d '{"key":"k1","value":"v1"}'
    HTTP/1.1 201 Created
    {"key":"k1","value":"v1"}

    $ curl -i -X POST localhost:8080/data -d '{"key":"k2"}'
    HTTP/1.1 400 Bad Request
    {"error":"key and value are required"}

    $ curl -i -X POST localhost:8080/data -d '{"key":"k2","value":"v2"}'
    HTTP/1.1 201 Created
    {"key":"k2","value":"v2"}

    $ curl localhost:8080/data
    {"k1":"v1","k2":"v2"}

    $ curl -i localhost:8080/data/k1
    HTTP/1.1 200 OK
    {"key":"k1","value":"v1"}

    $ curl -i localhost:8080/data/k9
    HTTP/1.1 404 Not Found
    {"error":"key k9 not found"}

    $ curl -i -X DELETE localhost:8080/data/k1
    HTTP/1.1 200 OK
    {"key":"k1","value":"v1"}

    $ curl -i -X DELETE localhost:8080/data/k1
    HTTP/1.1 404 Not Found
    {"error":"key k1 not found"}

    $ curl -i -X PUT localhost:8080/data -d '{"key":"k1","value":"v1"}'
    HTTP/1.1 405 Method Not Allowed
    Method Not Allowed

    $ curl -i localhost:8080/unknown
    HTTP/1.1 404 Not Found
    404 page not found

    $ curl localhost:8080/stats
    {"requests":11,"keys":1,"uptime_seconds":12}

Note: on Windows PowerShell those curl session commands need `\"` for inner quotes (`-d '{\"key\":\"k1\",\"value\":\"v1\"}'`) because PowerShell re-quotes arguments before passing them to curl. This is specifically related to POST k1, POST k2-no-value, POST k2 and PUT commands. 

## Race test

Terminal 1:

    go run -race .

Terminal 2:

    go run ./cmd/load

Expected:

    sent: 1000 (failed: 0)
    server: requests=1001 keys=1000 uptime=3s