package request

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/diamondoughnut/httpfromtcp/internal/headers"
)

// RequestLine contains the first line of an HTTP request (method, target, version)
type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// Request represents a complete HTTP request with line, headers, and body
type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
}

// State constants for parsing different parts of HTTP request
const (
	requestStateParsingRequestLine = 0
	requestStateParsingHeaders     = 1
	requestStateParsingBody        = 2
	requestStateDone               = 3
)

var state struct {
	finished int
}

const bufferSize = 1024

// RequestFromReader parses an HTTP request from a stream, handling chunked reading
func RequestFromReader(reader io.Reader) (*Request, error) {
	accumulatedStr := ""
	buff := make([]byte, bufferSize)
	readToIndex := 0
	req := Request{
		Headers: headers.NewHeaders(),
	}
	state.finished = 0
	expectedLen := int64(0)
	for state.finished < requestStateDone {
		r, err := reader.Read(buff)
		if err != nil {
			if err != io.EOF {
				readToIndex += r
				return &Request{}, err
			}
			readToIndex += r
			state.finished = requestStateDone
			break

		}
		readToIndex += r
		accumulatedStr += string(buff[:r])
		// Parse request line when first \r\n is found
		if state.finished == requestStateParsingRequestLine && strings.Contains(accumulatedStr, "\r\n") {
			firstLineEnd := strings.Index(accumulatedStr, "\r\n")
			requestLine := accumulatedStr[:firstLineEnd]
			_, err := req.parse([]byte(requestLine))
			if err != nil {
				return &req, err
			}
			// Remove processed request line and \r\n from buffer
			accumulatedStr = accumulatedStr[firstLineEnd+2:]
		}

		// Parse headers when complete headers (\r\n\r\n) are found
		if state.finished == requestStateParsingHeaders && strings.Contains(accumulatedStr, "\r\n\r\n") {
			headersEnd := strings.Index(accumulatedStr, "\r\n\r\n")
			headersData := accumulatedStr[:headersEnd]

			if headersData != "" {
				headerLines := strings.Split(headersData, "\r\n")
				for _, line := range headerLines {
					if line != "" {
						_, err := req.parse([]byte(line))
						if err != nil {
							return &req, err
						}
					}
				}
			}
			// Determine next state based on content-length header
			if req.Headers.Get("content-length") == "" || req.Headers.Get("content-length") == "0" {
				state.finished = requestStateDone
			} else {
				accumulatedStr = accumulatedStr[headersEnd+4:]
				state.finished = requestStateParsingBody
			}
		}

		// Parse body data when content-length indicates body exists
		if state.finished == requestStateParsingBody {
			if req.Body == nil {
				expectedLen, err = strconv.ParseInt(req.Headers.Get("content-length"), 10, 32)
				if err != nil {
					return &req, err
				}
			}
			if int64(len(accumulatedStr)) > expectedLen {
				return &req, fmt.Errorf("body size does not match content-length header: body length - %d != expected length - %d", len(accumulatedStr), expectedLen)
			}
			if int64(len(accumulatedStr)) < expectedLen {
				continue
			}
			req.Body = []byte(accumulatedStr)
			state.finished = requestStateDone
		}

	}

	// Final validation that body matches expected length
	if int64(len(req.Body)) < expectedLen {
		return &req, fmt.Errorf("body length shorter than value in content-length header: content-length: %d > body-length: %d", expectedLen, len(req.Body))
	}

	return &req, nil
}

// parseRequestLine extracts method, target, and version from first line
func parseRequestLine(line string) (RequestLine, error) {
	reqLine := RequestLine{}
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return reqLine, fmt.Errorf("improperly formated request line: %s -> METHOD /target HTTP/digit.digit", line)
	}
	if parts[0] != strings.ToUpper(parts[0]) {
		return reqLine, fmt.Errorf("method must be in all caps: %s -> METHOD", parts[0])
	}
	if !strings.Contains(parts[1], "/") {
		return reqLine, fmt.Errorf("request target must begin with '/' as a path: %s -> /target", parts[1])
	}
	if !strings.HasSuffix(parts[2], "1.1") {
		return reqLine, fmt.Errorf("http protocol malformed or incorrect - only 1.1 supported: %s -> HTTP/1.1", parts[2])
	}
	reqLine.Method = parts[0]
	reqLine.RequestTarget = parts[1]
	reqLine.HttpVersion = "1.1"
	return reqLine, nil
}

// parse handles state-based parsing of request components
func (r *Request) parse(data []byte) (int, error) {
	// Parse request line when in initial state
	if state.finished == requestStateParsingRequestLine {
		requestLine, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		}
		r.RequestLine = requestLine
		// Transition to headers parsing state
		state.finished = requestStateParsingHeaders
		return len(data), nil
	}

	// Parse headers when in headers parsing state
	if state.finished == requestStateParsingHeaders {
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return n, err
		}
		if done {
			state.finished = requestStateDone
		}
		return n, nil
	}

	if state.finished == requestStateDone {
		return 0, fmt.Errorf("error: trying to read data in a completed state")
	}

	return 0, fmt.Errorf("error: unknown state")
}