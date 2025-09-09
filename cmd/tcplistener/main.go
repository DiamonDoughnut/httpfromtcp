package main

import (
	"fmt"
	"log"
	"net"

	"github.com/diamondoughnut/httpfromtcp/internal/request"
)

// Simple TCP listener that parses and displays HTTP request lines
func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:42069")
	if err != nil {
		log.Printf("Error creating listener: %s\n", err.Error())
		return
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error receiving listener connection: %s\n", err.Error())
			return
		}
		defer conn.Close()
		fmt.Printf("connection accepted\n")
		// Parse HTTP request from TCP connection
		strChan, err := request.RequestFromReader(conn)
		if err != nil {
			log.Printf("Error parsing request line from request: %s\n", err.Error())
		}
		fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n", strChan.RequestLine.Method, strChan.RequestLine.RequestTarget, strChan.RequestLine.HttpVersion)
		fmt.Println("Connection closed")
	}
}

/*
func getLinesChannel(f io.ReadCloser) <-chan string {
	strChan := make(chan string)
	go func () {
		var str string
		for {
			packet := make([]byte, 8)
			_, err := f.Read(packet)
			if err != nil{
				if err == io.EOF {
					if str != "" {
						strChan <- str
					}
					f.Close()
					close(strChan)
					break
				}
				log.Printf("Error reading line to packet: %s\n",err.Error())
			}
			strpckts := strings.Split(string(packet), "\n")
			str += string(strpckts[0])
			if len(strpckts) > 1 {
				strChan <- str
				str = strpckts[len(strpckts) - 1]
			}

		}
	}()
	return strChan
}
*/