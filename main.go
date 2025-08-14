package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)

	go func() {
		defer f.Close()
		defer close(out)

		line := ""
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err != nil {
				break
			}

			data = data[:n]

			if i := bytes.IndexByte(data, '\n'); i != -1 {
				line += string(data[:i])
				data = data[i+1:]

				out <- line
				line = ""
			}

			line += string(data)

		}

		if len(line) != 0 {
			out <- line
		}

	}()

	return out
}

func main() {
	// file, err := os.Open("messages.txt")
	listener, err := net.Listen("tcp", ":42069")
	defer listener.Close()
	if err != nil {
		log.Fatal("error", "error", err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Connection failed!")
		}

		log.Println("New connection!")

		for line := range getLinesChannel(conn) {
			fmt.Printf("%s\n", line)
		}

	}

}
