package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

const addr = "127.0.0.1:8080"

func main() {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	log.Println("peek listening on", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("accept:", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("── new connection from", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	requestLine, err := readHead(reader)
	if err != nil {
		log.Println("read head:", err)
		return
	}

	if !strings.HasPrefix(requestLine, "CONNECT ") {
		body := "peek only observes; it does not forward yet\n"
		fmt.Fprintf(conn, "HTTP/1.1 501 Not Implemented\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
		return
	}

	if _, err := conn.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n")); err != nil {
		log.Println("write 200:", err)
		return
	}

	// TLS record:
	//    a 5-byte header (type, version x2, length x2), then `length` bytes of payload.
	header := make([]byte, 5)
	if _, err := io.ReadFull(reader, header); err != nil {
		log.Println("read TLS header:", err)
		return
	}
	length := binary.BigEndian.Uint16(header[3:5])
	payload := make([]byte, length)
	if _, err := io.ReadFull(reader, payload); err != nil {
		log.Println("read TLS payload:", err)
		return
	}

	fmt.Printf("TLS record: type=%#x version=%#x%02x length=%d bytes\n", header[0], header[1], header[2], length)
	fmt.Println("readable text inside it (runs of 8+ printable chars):")
	for _, s := range printableRuns(payload, 8) {
		fmt.Printf("  %q\n", s)
	}
	// We return here and close the connection. A real proxy would now dial
	//    the target and copy bytes both ways. We don't, so curl's TLS handshake fails.
}

// readHead prints every line of the request head and returns the first one.
func readHead(r *bufio.Reader) (string, error) {
	first := ""
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return first, err
		}
		fmt.Printf("%q\n", line)
		if first == "" {
			first = line
		}
		if line == "\r\n" { // blank line = end of headers
			return first, nil
		}
	}
}

// printableRuns returns stretches of printable ASCII at least min chars long,
// like the `strings` command does.
func printableRuns(b []byte, min int) []string {
	var runs []string
	start := -1
	for i := 0; i <= len(b); i++ {
		printable := i < len(b) && b[i] >= 0x20 && b[i] < 0x7f
		if printable && start < 0 {
			start = i
		}
		if !printable && start >= 0 {
			if i-start >= min {
				runs = append(runs, string(b[start:i]))
			}
			start = -1
		}
	}
	return runs
}
