HTTP Request Logger (Go)

A simple backend service written in Go that logs incoming HTTP request information and stores it in a JSON file using middleware.

This project focuses on understanding how servers collect request metadata in real-world backend systems.

Features

Logs HTTP requests automatically using middleware

Stores logs in JSON (one log per line)

Captures request metadata and performance data

No frontend required

Built using Go’s standard net/http package

Logged Information

For every incoming request, the service logs:

Timestamp

HTTP method

Request path

Client IP address

Protocol (HTTP/1.1, HTTP/2)

User-Agent

Referer

Accept-Language

Accept-Encoding

Content-Type

Content-Length

Request latency (in milliseconds)
