package telnet

import (
	"bufio"
	"flag"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"time"
)

// ParseArguments parses the command-line flags and arguments.
// Returns host, port, and timeout.
func ParseArguments() (string, string, time.Duration) {
	timeoutFlag := flag.Duration("timeout", 10*time.Second, "connection timeout")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		log.Fatal("Usage: go-telnet [--timeout=10s] host port")
	}
	host := args[0]
	port := args[1]
	return host, port, *timeoutFlag
}

// EstablishConnection dials the TCP connection with the given timeout.
// Returns the connection or logs fatal error.
func EstablishConnection(host, port string, timeout time.Duration) net.Conn {
	address := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		log.Fatalf("Failed to connect to %s: %v", address, err)
	}
	log.Printf("Connected to %s", address)
	return conn
}

// HandleStdinToConn reads from STDIN and writes to the connection.
func HandleStdinToConn(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text() + "\n"
		_, err := conn.Write([]byte(line))
		if err != nil {
			log.Printf("Error writing to connection: %v", err)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from STDIN: %v", err)
	} else {
		log.Println("EOF from STDIN (Ctrl+D pressed)")
	}
	// Close the write side
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		tcpConn.CloseWrite()
	}
}

// HandleConnToStdout reads from the connection and writes to STDOUT.
func HandleConnToStdout(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	_, err := io.Copy(os.Stdout, conn)
	if err != nil {
		log.Printf("Error reading from connection: %v", err)
	} else {
		log.Println("Connection closed by server")
	}
}
