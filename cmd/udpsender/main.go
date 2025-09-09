package udpsender

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

// UDP client that sends user input to a UDP server
func main() {
	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:42069")
	if err != nil {
		log.Printf("Error resolving UDP address: %s\n", err.Error())
	}
	// Establish UDP connection to remote address
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		log.Printf("Error creating UDP connection: %s", err.Error())
	}
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	// Interactive loop to send user input over UDP
	for {
		fmt.Printf(">")
		input, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			log.Printf("Error reading input line: %s\n", err.Error())
		}
		if err == io.EOF {
			err = nil
		}
		_, err = conn.Write([]byte(input))
		if err != nil {
			log.Printf("Error writing to UDP connection: %s\n", err.Error())
		}
	}
}