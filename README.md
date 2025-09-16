# Go Load Balancer

A simple reverse proxy & load balancer written in Go.  
Inspired by Nginx/HAProxy, but minimal and educational.

## Features
- Reverse proxy for HTTP requests
- Round-robin load balancing
- Health checks (skip dead servers)
- Built only with Go standard library

## Run
```bash
go run ./cmd/main.go
```
