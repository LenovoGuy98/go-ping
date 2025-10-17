package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	service := flag.String("service", "tcp", "Service to ping (tcp, http, https, ssh)")
	port := flag.Int("port", 0, "Port to ping")
	help := flag.Bool("help", false, "Show help message")
	flag.Parse()

	if *help || len(flag.Args()) < 1 {
		printHelp()
		os.Exit(0)
	}

	address := flag.Arg(0)

	switch *service {
	case "tcp":
		pingTCP(address, *port)
	case "http":
		pingHTTP(address)
	case "https":
		pingHTTPS(address)
	case "ssh":
		if *port == 0 {
			*port = 22
		}
		pingTCP(address, *port)
	default:
		fmt.Printf("Unknown service type: %s\n", *service)
		os.Exit(1)
	}
}

func pingTCP(address string, port int) {
	var fullAddress string
	if port != 0 {
		fullAddress = net.JoinHostPort(address, strconv.Itoa(port))
	} else {
		fullAddress = address
	}
	conn, err := net.DialTimeout("tcp", fullAddress, 5*time.Second)
	if err != nil {
		fmt.Printf("[DOWN] %s is not responding\n", fullAddress)
		os.Exit(1)
	}
	defer conn.Close()
	fmt.Printf("[UP] %s is responding\n", fullAddress)
}

func pingHTTP(address string) {
	resp, err := http.Get("http://" + address)
	if err != nil || resp.StatusCode >= 400 {
		fmt.Printf("[DOWN] %s is not responding\n", address)
		os.Exit(1)
	}
	defer resp.Body.Close()
	fmt.Printf("[UP] %s is responding\n", address)
}

func pingHTTPS(address string) {
	resp, err := http.Get("https://" + address)
	if err != nil || resp.StatusCode >= 400 {
		fmt.Printf("[DOWN] %s is not responding\n", address)
		os.Exit(1)
	}
	defer resp.Body.Close()
	fmt.Printf("[UP] %s is responding\n", address)
}

func printHelp() {
	fmt.Println("Usage: go-ping [options] <host>")
	fmt.Println("Options:")
	flag.PrintDefaults()
}
