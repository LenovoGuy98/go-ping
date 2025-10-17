# Go Ping

A simple CLI tool to ping services/endpoints and report their status.

## About

This tool allows you to check the status of various services like TCP, HTTP, HTTPS, and SSH. You can specify the service type, port, and host to ping.

## Usage

```
go run main.go [options] <host>
```

### Options

| Flag      | Description                                       | Default |
|-----------|---------------------------------------------------|---------|
| `-service`| Service to ping (tcp, http, https, ssh)           | `tcp`   |
| `-port`   | Port to ping                                      | `0`     |
| `-help`   | Show help message                                 | `false` |

## Examples

### TCP Ping

```
go run main.go -service=tcp -port=80 google.com
```

### HTTP Ping

```
go run main.go -service=http google.com
```

### HTTPS Ping

```
go run main.go -service=https google.com
```

### SSH Ping

```
go run main.go -service=ssh -port=22 ssh.example.com
```
