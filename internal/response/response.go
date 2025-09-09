package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/diamondoughnut/httpfromtcp/internal/headers"
)

const (
	StatusResponseOK         = 200
	StatusResponseBadRequest = 400
	StatusResponseError      = 500
)

// StatusCode represents an HTTP status code and optional reason phrase
type StatusCode struct {
	Code   int
	Reason string
}

// Writer state constants for enforcing proper HTTP response order
const (
	WriterStateStatusLine = 0
	WriterStateHeaders    = 1
	WriterStateBody       = 2
	WriterStateTrailers   = 3
	WriterStateDone       = 4
)

// Writer manages HTTP response construction with state validation
type Writer struct {
	WriterState    int
	Connection     io.Writer
	StatusLine     []byte
	DefaultHeaders DefaultHeaders
	Headers        [][]byte
	Body           []byte
}

// WriteStatusLine formats and stores the HTTP status line
func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.WriterState != WriterStateStatusLine {
		return fmt.Errorf("attempting to write status line in wrong state")
	}
	statusLine := "HTTP/1.1 "
	switch statusCode.Code {
	case StatusResponseOK:
		statusLine += "200 OK"
	case StatusResponseBadRequest:
		statusLine += "400 Bad Request"
	case StatusResponseError:
		statusLine += "500 Internal Server Error"
	default:
		statusLine += strconv.Itoa(statusCode.Code)
	}
	w.StatusLine = []byte(statusLine + "\r\n")
	w.WriterState = WriterStateHeaders
	return nil
}

// DefaultHeaders holds common HTTP headers with default values
type DefaultHeaders struct {
	Connection       string
	ContentType      string
	TransferEncoding string
}

// SetDefaultHeader configures standard headers like Content-Type and Transfer-Encoding
func (w *Writer) SetDefaultHeader(key, value string) {
	if key == "Content-Type" {
		w.DefaultHeaders.ContentType = value
	}
	if key == "Connection" {
		w.DefaultHeaders.Connection = value
	}
	if key == "Transfer-Encoding" {
		w.DefaultHeaders.TransferEncoding = value
	}
}

// GetDefaultHeaders creates headers collection with appropriate Content-Length or Transfer-Encoding
func (w *Writer) GetDefaultHeaders(contentLen int) headers.Headers {
	if w.DefaultHeaders.ContentType == "" {
		w.DefaultHeaders.ContentType = "text/plain"
	}
	if w.DefaultHeaders.Connection == "" {
		w.DefaultHeaders.Connection = "close"
	}
	heads := headers.NewHeaders()
	if w.DefaultHeaders.TransferEncoding != "chunked" {
		heads.Data["Content-Length"] = strconv.Itoa(contentLen)
	} else {
		heads.Data["Transfer-Encoding"] = w.DefaultHeaders.TransferEncoding
	}
	heads.Data["Connection"] = w.DefaultHeaders.Connection
	heads.Data["Content-Type"] = w.DefaultHeaders.ContentType
	return heads
}

// WriteHeaders formats and stores HTTP headers with proper CRLF termination
func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.WriterState != WriterStateHeaders {
		return fmt.Errorf("attempting to write headers in wrong state")
	}
	for key, value := range headers.Data {
		header := fmt.Sprintf("%s: %s\r\n", key, value)
		w.Headers = append(w.Headers, []byte(header))

	}
	w.Headers = append(w.Headers, []byte("\r\n"))
	w.WriterState = WriterStateBody
	return nil
}

// WriteBody stores response body data for later transmission
func (w *Writer) WriteBody(body []byte) (int, error) {
	if w.WriterState != WriterStateBody {
		return 0, fmt.Errorf("attempting to write body in wrong state")
	}
	w.Body = body
	w.WriterState = WriterStateDone
	return len(body), nil
}

// WriteResponse sends complete buffered response (status + headers + body) to connection
func (w *Writer) WriteResponse(conn io.Writer) error {
	// Write status line
	_, err := conn.Write(w.StatusLine)
	if err != nil {
		return err
	}

	// Write headers
	for _, header := range w.Headers {
		_, err := conn.Write(header)
		if err != nil {
			return err
		}
	}

	// Write body
	_, err = conn.Write(w.Body)
	if err != nil {
		return err
	}

	return nil
}

// WriteHeadersNow immediately sends status line and headers to connection (for streaming)
func (w *Writer) WriteHeadersNow() error {
	_, err := w.Connection.Write(w.StatusLine)
	if err != nil {
		return err
	}
	for _, header := range w.Headers {
		_, err := w.Connection.Write(header)
		if err != nil {
			return err
		}
	}
	return nil
}

// WriteChunkedBody sends a single chunk in HTTP chunked encoding format
func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	length := 0
	n, err := fmt.Fprintf(w.Connection, "%x\r\n", len(p))
	if err != nil {
		return 0, err
	}
	length += n
	n, err = w.Connection.Write(p)
	if err != nil {
		return 0, err
	}
	length += n
	n, err = fmt.Fprintf(w.Connection, "\r\n")
	if err != nil {
		return 0, err
	}
	length += n
	return length, nil
}

// WriteChunkedBodyDone sends the final chunk marker (0\r\n) for chunked encoding
func (w *Writer) WriteChunkedBodyDone() (int, error) {
	r, err := w.Connection.Write([]byte("0\r\n"))
	if err != nil {
		return 0, err
	}
	w.WriterState = WriterStateTrailers
	return r, nil
}

// WriteTrailers sends final chunk marker followed by trailer headers and termination
func (w *Writer) WriteTrailers(h headers.Headers) error {
	w.WriteChunkedBodyDone()
	for key, value := range h.Data {
		_, err := fmt.Fprintf(w.Connection, "%s: %s\r\n", key, value)
		if err != nil {
			return err
		}
	}
	w.Connection.Write([]byte("\r\n"))
	w.WriterState = WriterStateDone
	return nil
}