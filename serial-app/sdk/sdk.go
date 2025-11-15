package sdk

import (
	"fmt"
	"io"
	"time"

	"go.bug.st/serial"
)

type SDK struct {
	portName string
	port     serial.Port
}

// New creates a new SDK instance and connects to the serial port
func New(portName string) (*SDK, error) {
	sdk := &SDK{
		portName: portName,
	}
	return sdk, sdk.connect()
}

// connect establishes connection to the serial device
func (s *SDK) connect() error {
	// Configure serial port settings according to documentation
	// Baudrate: 115200, Parity: None, Databits: 8, Stopbits: 1
	mode := &serial.Mode{
		BaudRate: 115200,           // EPC uses 115200 baud
		Parity:   serial.NoParity,  // No parity
		DataBits: 8,                // 8 data bits
		StopBits: serial.OneStopBit, // 1 stop bit
	}

	// Open the serial port
	port, err := serial.Open(s.portName, mode)
	if err != nil {
		return fmt.Errorf("failed to open serial port %s: %w", s.portName, err)
	}

	// Set read timeout to prevent blocking forever
	err = port.SetReadTimeout(100 * time.Millisecond)
	if err != nil {
		port.Close()
		return fmt.Errorf("failed to set read timeout: %w", err)
	}

	s.port = port
	fmt.Printf("Successfully connected to %s\n", s.portName)
	return nil
}

// ReceiveEvent reads feedback from device and converts to event name
func (s *SDK) ReceiveEvent() (string, error) {
	// Read one frame from serial port
	frame, err := s.readFrame()
	if err != nil {
		return "", err
	}

	// If no frame received (timeout), return empty string
	if frame == nil {
		return "", nil
	}

	// Parse the raw frame into structured data
	parsedFrame, err := ParseFrame(frame)
	if err != nil {
		return "", fmt.Errorf("failed to parse frame: %w", err)
	}

	// Interpret the frame into human-readable event
	event, err := InterpretFrame(parsedFrame)
	if err != nil {
		return "", fmt.Errorf("failed to interpret frame: %w", err)
	}

	return event, nil
}

// readFrame reads one complete frame from the serial port
// Returns nil if timeout (no data available)
func (s *SDK) readFrame() ([]byte, error) {
	// Buffer to accumulate frame data
	var frameBuffer []byte

	// Step 1: Find STX (0x02) - start of frame marker
	stxFound := false
	for !stxFound {
		buf := make([]byte, 1)
		n, err := s.port.Read(buf)

		// Handle timeout (no data available)
		if err != nil {
			if err == io.EOF {
				return nil, nil // No data, return nil
			}
			// Check if it's a timeout error (this is normal)
			if err.Error() == "timeout" || err.Error() == "read timeout" {
				return nil, nil
			}
			return nil, fmt.Errorf("error reading STX: %w", err)
		}

		if n == 0 {
			return nil, nil // No data read
		}

		// Check if we found STX marker
		if buf[0] == STX {
			stxFound = true
			frameBuffer = append(frameBuffer, buf[0])
		}
		// If not STX, keep reading until we find it
	}

	// Step 2: Read header (6 bytes after STX)
	// [Direction][LaneType][Group][Key][Mode][DataLength]
	header := make([]byte, 6)
	n, err := s.readExact(header)
	if err != nil {
		return nil, fmt.Errorf("error reading header: %w", err)
	}
	if n != 6 {
		return nil, fmt.Errorf("incomplete header: expected 6 bytes, got %d", n)
	}
	frameBuffer = append(frameBuffer, header...)

	// Step 3: Get data length from header (byte 6 = index 6 in frameBuffer)
	dataLength := int(frameBuffer[6])

	// Validate data length
	if dataLength > MaxDataSize {
		return nil, fmt.Errorf("invalid data length: %d (max: %d)", dataLength, MaxDataSize)
	}

	// Step 4: Read data bytes (if any)
	if dataLength > 0 {
		data := make([]byte, dataLength)
		n, err := s.readExact(data)
		if err != nil {
			return nil, fmt.Errorf("error reading data: %w", err)
		}
		if n != dataLength {
			return nil, fmt.Errorf("incomplete data: expected %d bytes, got %d", dataLength, n)
		}
		frameBuffer = append(frameBuffer, data...)
	}

	// Step 5: Read checksum (1 byte)
	checksum := make([]byte, 1)
	n, err = s.readExact(checksum)
	if err != nil {
		return nil, fmt.Errorf("error reading checksum: %w", err)
	}
	if n != 1 {
		return nil, fmt.Errorf("incomplete checksum")
	}
	frameBuffer = append(frameBuffer, checksum[0])

	// Frame complete!
	return frameBuffer, nil
}

// readExact reads exactly len(buf) bytes from serial port
// Returns number of bytes read and error if any
func (s *SDK) readExact(buf []byte) (int, error) {
	totalRead := 0
	toRead := len(buf)

	// Keep reading until we have all bytes
	for totalRead < toRead {
		n, err := s.port.Read(buf[totalRead:])
		if err != nil {
			if err == io.EOF {
				break
			}
			return totalRead, err
		}
		if n == 0 {
			// No data available, but we need more
			time.Sleep(10 * time.Millisecond)
			continue
		}
		totalRead += n
	}

	return totalRead, nil
}

// SendCommand sends a command to the device
// Command format: hex string like "02 01 00 50 01 00 01 00 02"
func (s *SDK) SendCommand(cmd string) error {
	// TODO: Parse hex string and convert to bytes
	// For now, just a placeholder
	return fmt.Errorf("SendCommand not yet implemented")
}

// Close closes the serial port connection
func (s *SDK) Close() error {
	if s.port != nil {
		return s.port.Close()
	}
	return nil
}