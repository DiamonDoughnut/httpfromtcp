package headers

import (
	"fmt"
	"strings"
)

// Headers represents HTTP headers as a case-insensitive map
type Headers struct {
	Data map[string]string
}

// NewHeaders creates a new empty headers collection
func NewHeaders() Headers {
	headers := Headers{Data: make(map[string]string)}
	return headers
}

// Parse processes a single header line from HTTP request data
func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	dataString := string(data)
	dataRead := 0

	// Empty data means we need more input
	if dataString == "" {
		return 0, false, nil
	}

	// Check for improperly formatted headers (space before colon)
	if strings.Contains(dataString, " :") {
		return 0, false, fmt.Errorf("improperly formatted header: %s", dataString)
	}

	// Parse the single header line
	r, err := h.parseSingleHeader(dataString)
	if err != nil {
		return 0, false, err
	}
	dataRead += r
	return dataRead, false, nil
}

// parseSingleHeader extracts name-value pair from a header line
func (h Headers) parseSingleHeader(dataString string) (n int, err error) {
	dataRead := len(dataString)

	// Trim whitespace from the entire header line
	dataString = strings.TrimSpace(dataString)

	// Split on ": " to separate header name and value
	dataStringParts := strings.Split(dataString, ": ")

	// Must have exactly 2 parts (name and value)
	if len(dataStringParts) != 2 {
		return dataRead, fmt.Errorf("improperly formatted header: %s", dataString)
	}

	// Trim whitespace from header name and value
	headerName := strings.TrimSpace(dataStringParts[0])
	headerValue := strings.TrimSpace(dataStringParts[1])

	// Header name cannot be empty
	if headerName == "" {
		return dataRead, fmt.Errorf("empty header name: %s", dataString)
	}

	// Header value can be empty but not nil
	if len(dataStringParts) < 2 {
		return dataRead, fmt.Errorf("missing header value: %s", dataString)
	}

	// Store header with lowercase name for case-insensitive lookup
	lowerName := strings.ToLower(headerName)
	_, exists := h.Data[lowerName]
	if !exists {
		h.Data[lowerName] = headerValue
	} else {
		// Duplicate headers are combined with comma separation
		h.Data[lowerName] += ", " + headerValue
	}

	return dataRead, nil
}

// Get retrieves a header value by key (case-insensitive)
func (h *Headers) Get(key string) (value string) {
	value, ok := h.Data[key]
	if ok {
		return value
	}
	return ""
}

// Set allows overriding a header value instead of appending to it
func (h *Headers) Set(key, value string) {
	lowerKey := strings.ToLower(key)
	h.Data[lowerKey] = value
}