// ocpi package has shared ocpi transport helpers.
package ocpi

import (
	"crypto/rand"
	"fmt"
	"net/http"
)

const (
	RequestIDHeader     = "X-Request-ID"
	CorrelationIDHeader = "X-Correlation-ID"
)

// below func addingUUIDv4 message identifiers when they are absent
// every outbound ocpi request must carry both headers. Callers may prepopulate either value when they need to preserve existing correlation chain
func EnsureMessageHeaders(req *http.Request) error {
	if req == nil {
		return fmt.Errorf("cannot add OCPI headers to a nil request")
	}
	// oreserve ids supplied by a caller so retries and forwarded requests can remain part of the same distributed trace. Generating only missing values
	if req.Header.Get(RequestIDHeader) == "" {
		id, err := NewMessageID()
		if err != nil {
			return fmt.Errorf("generate OCPI request ID: %w", err)
		}
		req.Header.Set(RequestIDHeader, id)
	}
	if req.Header.Get(CorrelationIDHeader) == "" {
		id, err := NewMessageID()
		if err != nil {
			return fmt.Errorf("generate OCPI correlation ID: %w", err)
		}
		req.Header.Set(CorrelationIDHeader, id)
	}
	return nil
}

// this func giving a random UUIDv4 suitable for an ocpi message id
func NewMessageID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40 // UUID version 4
	value[8] = (value[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		value[0:4], value[4:6], value[6:8], value[8:10], value[10:16]), nil
}
