package printer

// Printer is the interface for different thermal printer connections.
type Printer interface {
	Write(p []byte) (n int, err error)
	Close() error
}
