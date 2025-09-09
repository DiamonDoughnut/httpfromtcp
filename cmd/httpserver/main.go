package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/diamondoughnut/httpfromtcp/internal/headers"
	"github.com/diamondoughnut/httpfromtcp/internal/request"
	"github.com/diamondoughnut/httpfromtcp/internal/response"
	"github.com/diamondoughnut/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	_, err := server.Serve(Handler, port)
	if err != nil {
		log.Fatal(err)
	}
	select {}
}

// Handler routes HTTP requests to appropriate responses based on path
func Handler(w io.Writer, req *request.Request) *server.HandlerError {
	writer := response.Writer{Connection: w}
	path := req.RequestLine.RequestTarget

	// Return 400 error with HTML response
	if path == "/yourproblem" {
		responseHtml := "<html><head><title>400 Bad Request</title></head><body><h1>Bad Request</h1><p>Your request honestly kinda sucked.</p></body></html>"
		writer.SetDefaultHeader("Content-Type", "text/html")
		writer.WriteStatusLine(response.StatusCode{Code: 400})
		writer.WriteHeaders(writer.GetDefaultHeaders(len(responseHtml)))
		writer.WriteBody([]byte(responseHtml))
		writer.WriteResponse(w)
		return nil
	}

	// Return 500 error with HTML response
	if path == "/myproblem" {
		responseHtml := "<html><head><title>500 Internal Server Error</title></head><body><h1>Internal Server Error</h1><p>Okay, you know what? This one is on me.</p></body></html>"
		writer.SetDefaultHeader("Content-Type", "text/html")
		writer.WriteStatusLine(response.StatusCode{Code: 500}) // Fixed: was 400, should be 500
		writer.WriteHeaders(writer.GetDefaultHeaders(len(responseHtml)))
		writer.WriteBody([]byte(responseHtml))
		writer.WriteResponse(w)
		return nil
	}

	// Proxy requests to httpbin.org with chunked encoding
	if strings.HasPrefix(path, "/httpbin/") {

		xPath := strings.TrimPrefix(path, "/httpbin/")
		proxyPath := fmt.Sprintf("https://httpbin.org/%s", xPath)
		res, err := http.Get(proxyPath)
		if err != nil {
			return &server.HandlerError{StatusCode: 400, Message: err.Error()}
		}
		defer res.Body.Close()
		writer.WriteStatusLine(response.StatusCode{Code: 200})
		writer.SetDefaultHeader("Content-Type", res.Header.Get("Content-Type"))
		writer.SetDefaultHeader("Transfer-Encoding", "chunked")
		writer.WriteHeaders(writer.GetDefaultHeaders(0))
		writer.WriteHeadersNow()
		buffer := make([]byte, 1024)
		fullBody := make([]byte, 0)
		done := false
		// Stream response body in 1024-byte chunks
		for !done {
			r, err := res.Body.Read(buffer)
			if err != nil {
				if err == io.EOF {
					done = true
					if r > 0 {
						_, err := writer.WriteChunkedBody(buffer[:r])
						if err != nil {
							return &server.HandlerError{StatusCode: 400, Message: err.Error()}
						}
						fullBody = append(fullBody, buffer[:r]...)
					}
					break
				}
				return &server.HandlerError{StatusCode: 400, Message: err.Error()}
			}
			if r == 0 {
				done = true
				break
			}
			_, err = writer.WriteChunkedBody(buffer[:r])
			if err != nil {
				return &server.HandlerError{StatusCode: 400, Message: err.Error()}
			}
			fullBody = append(fullBody, buffer[:r]...)
		}

		// Add trailer headers with content hash and length
		h := headers.NewHeaders()
		h.Data["X-Content-SHA256"] = fmt.Sprintf("%x", sha256.Sum256(fullBody))
		h.Data["X-Content-Length"] = fmt.Sprintf("%d", len(fullBody))
		writer.WriteTrailers(h)

		return nil
	}

	// Serve video file from assets directory
	if path == "/video" {
		file, err := os.ReadFile("assets/vim.mp4")
		if err != nil {
			return &server.HandlerError{StatusCode: 500, Message: err.Error()}
		}
		err = writer.WriteStatusLine(response.StatusCode{Code: 200})
		if err != nil {
			return &server.HandlerError{StatusCode: 500, Message: err.Error()}
		}
		writer.SetDefaultHeader("Content-Type", "video/mp4")
		err = writer.WriteHeaders(writer.GetDefaultHeaders(len(file)))
		if err != nil {
			return &server.HandlerError{StatusCode: 500, Message: err.Error()}
		}
		_, err = writer.WriteBody(file)
		if err != nil {
			return &server.HandlerError{StatusCode: 500, Message: err.Error()}
		}
		err = writer.WriteResponse(writer.Connection)
		if err != nil {
			return &server.HandlerError{StatusCode: 500, Message: err.Error()}
		}
		return nil
	}

	// Default success response with HTML
	responseHtml := "<html><head><title>200 OK</title></head><body><h1>Success!</h1><p>Your request was an absolute banger.</p></body></html>"
	writer.SetDefaultHeader("Content-Type", "text/html")
	writer.WriteStatusLine(response.StatusCode{Code: 200}) // Fixed: was 400, should be 200
	writer.WriteHeaders(writer.GetDefaultHeaders(len(responseHtml)))
	writer.WriteBody([]byte(responseHtml))
	writer.WriteResponse(w)
	return nil
}