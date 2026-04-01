# Concurrent Network Threat Scanner (Go)

## Description

This project is a basic concurrent network scanner built in Go that identifies open ports on a target host by attempting TCP connections. It uses goroutines to scan multiple ports simultaneously and maps detected ports to common services with a simple risk classification. This is currently a v0.1 version, focusing on core functionality and foundational understanding of networking and concurrency concepts.

## Project Structure

```
Network-Scanner/
│   .gitignore
│   go.mod
│   main.go
│
├───report
│       report.go
│
├───scanner
│       scanner.go
│       worker.go
│
├───service
│       service.go
│
└───utils
        config.go
```
