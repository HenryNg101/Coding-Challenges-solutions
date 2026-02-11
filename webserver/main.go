package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

/*

Background info: A socket is an OS-managed endpoint for bidirectional byte streams. It is:

- Identified by (IP, port, protocol)
- Managed by the kernel
- Can block, buffer, timeout
- Has state (LISTEN, ESTABLISHED, CLOSE_WAIT, etc.)

How a programs use socket works ?

1. Create a socket: Program ask for a socket, a TCP endpoint
2. Bind it to a port and address (localhost)
3. Listen: Change state to LISTEN
4. Accept: Client connects -> Kernel do TCP handshake -> Creates new socket -> Return to the program
5. Read/Write: Read raw bytes, then write them. Just working with streams here

That works for connection-oriented protocols like (So, TCP-based protocols)

HTTP comes in the last step. The socket reads bytes, interpret them as text based on the rule of the protocol,
applies rules of HTTP protocol, writes response bytes

We will implement HTTP/1.1
*/

func get_request(path string) string {
	if path == "/" {
		homepage, read_err := os.ReadFile("public/index.html")

		if read_err != nil {
			log.Fatal(read_err)
		}

		return fmt.Sprintf(
			"HTTP/1.1 200 OK\r\n\r\n%s",
			homepage,
		)
	}
	return "HTTP/1.1 404 Not Found\r\n\r\n"
}

func handleConnection(conn net.Conn) {
	fmt.Printf("Client connected from %s\n", conn.RemoteAddr().String())

	// Read bytes from the connection
	byte_reader := bufio.NewReader(conn)
	data_lines := make([]string, 0)
	for {
		line, err := byte_reader.ReadString('\n')
		if err != nil {
			break
		}

		_, print_err := fmt.Print(line)

		if print_err != nil {
			log.Fatal(print_err)
		}

		data_lines = append(data_lines, line)

		if line == "\r\n" {
			break
		}
	}

	// Work based on request type
	request_info := strings.Split(data_lines[0], " ")

	switch request_info[0] {
	case "GET":
		conn.Write([]byte(get_request(request_info[1])))
	default:
		conn.Write([]byte("HTTP/1.1 400 Invalid request\r\n\r\n"))
	}

	conn.Close()
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		// handle error
		log.Fatal(err)
	}
	defer listener.Close()

	// Infinite loop, handle every requests until the server is shutdown (In case of local server, by Ctrl-C)
	for {
		client_conn, err := listener.Accept()
		if err != nil {
			// handle error
			log.Fatal(err)
		}
		// defer client_conn.Close() // Close the TCP socket after all done

		// go handleConnection(client_conn)
		handleConnection(client_conn)
	}
}
