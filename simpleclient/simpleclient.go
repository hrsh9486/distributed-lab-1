package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func receiver(conn net.Conn) {
	reader := bufio.NewReader(conn)
	msg, _ := reader.ReadString('\n')
	fmt.Println(msg)
}
func main() {
	stdin := bufio.NewReader(os.Stdin)
	conn, _ := net.Dial("tcp", "127.0.0.1:8002")
	for {
		fmt.Printf("Enter text ->")
		msg, _ := stdin.ReadString('\n')
		fmt.Fprintln(conn, msg)
		receiver(conn)

	}
}
