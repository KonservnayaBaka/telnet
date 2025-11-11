package main

import (
	"log"
	"sync"
	"telnet/telnet"
)

func main() {
	host, port, timeout := telnet.ParseArguments()
	conn := telnet.EstablishConnection(host, port, timeout)
	defer conn.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go telnet.HandleStdinToConn(conn, &wg)
	go telnet.HandleConnToStdout(conn, &wg)

	wg.Wait()
	log.Println("Connection closed")
}
