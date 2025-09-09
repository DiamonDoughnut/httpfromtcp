package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync/atomic"

	"github.com/diamondoughnut/httpfromtcp/internal/request"
	"github.com/diamondoughnut/httpfromtcp/internal/response"
)

// Server manages TCP connections and routes them to HTTP handlers
type Server struct {
	listener  net.Listener
	handler   Handler
	Writer    response.Writer
	accepting atomic.Bool
}

// Serve starts HTTP server on specified port with given handler
func Serve(handler Handler, port int) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		log.Fatal(err.Error())
	}

	server := Server{}

	server.listener = listener
	server.handler = handler
	server.accepting.Store(true)

	go server.listen()

	return &server, nil

}

// Close shuts down the server and stops accepting new connections
func (s *Server) Close() error {
	err := s.listener.Close()
	if err != nil {
		return err
	}
	s.listener = nil
	s.accepting.Store(false)
	return nil
}

// listen accepts incoming connections and spawns handlers
func (s *Server) listen() {
	for s.accepting.Load() {
		conn, err := s.listener.Accept()
		if err != nil && s.accepting.Load() {
			log.Printf("Connection Error: %s", err.Error())
		}
		s.Writer.Connection = conn
		go s.handle(conn)
	}
}

// handle processes individual HTTP requests through the connection
func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	request, err := request.RequestFromReader(conn)
	if err != nil {
		log.Printf("Error parsing request: %s", err.Error())
		return
	}

	// Call the handler - it will write the complete response directly to conn
	handlerErr := s.handler(conn, request)
	if handlerErr != nil {
		HandlerErrorToIoWriter(*handlerErr, conn)
		return
	}
	// Handler has written the complete response, nothing more to do
}

// Handler function signature for processing HTTP requests
type Handler func(w io.Writer, req *request.Request) *HandlerError

// HandlerError represents an HTTP error response
type HandlerError struct {
	StatusCode int
	Message    string
}

// HandlerErrorToIoWriter sends formatted error response to client
func HandlerErrorToIoWriter(handlerError HandlerError, conn net.Conn) {
	writer := &response.Writer{Connection: conn}
	writer.WriteStatusLine(response.StatusCode{Code: handlerError.StatusCode})
	writer.WriteHeaders(writer.GetDefaultHeaders(len(handlerError.Message)))
	writer.WriteBody([]byte(handlerError.Message))
	writer.WriteResponse(conn)
}