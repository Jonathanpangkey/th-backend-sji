package sdk

import "fmt"

// Protocol constants
const (
	STX byte = 0x02 // Start of text marker
	
	// Direction values
	DirIPCToEPC byte = 0x01 // Command from IPC to EPC
	DirEPCToIPC byte = 0x02 // Feedback from EPC to IPC
	
	// Key values (message types)
	KeyDoorStatus  byte = 0x15 // Door status feedback
	KeyUserMove    byte = 0x21 // User movement status
	KeyFraudEvent  byte = 0x25 // Fraud detection events
	KeyTimeout     byte = 0x27 // Timeout events
	KeyEmergency   byte = 0x23 // Emergency and power events
	
	// Frame size constants
	MinFrameSize = 9 // STX + 6 header bytes + data length + checksum (minimum with 0 data)
	MaxDataSize  = 120
)

// Frame represents a parsed protocol frame
type Frame struct {
	STX        byte
	Direction  byte
	LaneType   byte
	Group      byte
	Key        byte
	Mode       byte
	DataLength byte
	Data       []byte
	Checksum   byte
}

// calculateChecksum computes XOR checksum for the frame
// Checksum = XOR of all bytes from STX to last data byte
func calculateChecksum(data []byte) byte {
	if len(data) == 0 {
		return 0
	}
	
	checksum := data[0]
	for i := 1; i < len(data); i++ {
		checksum ^= data[i]
	}
	return checksum
}

// validateFrame checks if the frame is valid
// Returns true if:
// 1. Starts with STX (0x02)
// 2. Has minimum required length
// 3. Checksum matches
func validateFrame(frame []byte) bool {
	// Check minimum size
	if len(frame) < MinFrameSize {
		return false
	}
	
	// Check STX marker
	if frame[0] != STX {
		return false
	}
	
	// Get data length from frame
	dataLength := int(frame[6])
	
	// Check if frame has correct total length
	// STX (1) + Direction (1) + LaneType (1) + Group (1) + Key (1) + Mode (1) + DataLength (1) + Data (N) + Checksum (1)
	// = 7 (fixed fields) + dataLength + 1 (checksum)
	expectedLength := 7 + dataLength + 1
	if len(frame) != expectedLength {
		return false
	}
	
	// Calculate expected checksum (all bytes except the last one)
	expectedChecksum := calculateChecksum(frame[:len(frame)-1])
	
	// Get actual checksum (last byte)
	actualChecksum := frame[len(frame)-1]
	
	return expectedChecksum == actualChecksum
}

// parseFrameHeader extracts header fields from the frame
// Returns: direction, laneType, group, key, mode, dataLength
func parseFrameHeader(frame []byte) (dir, laneType, group, key, mode, dataLen byte) {
	if len(frame) < 8 {
		return 0, 0, 0, 0, 0, 0
	}
	
	return frame[1], frame[2], frame[3], frame[4], frame[5], frame[6]
}

// ParseFrame converts raw bytes into a Frame struct (EXPORTED for testing)
func ParseFrame(rawData []byte) (*Frame, error) {
	// Validate frame first
	if !validateFrame(rawData) {
		return nil, fmt.Errorf("invalid frame: checksum mismatch or malformed data")
	}
	
	// Extract header
	dir, laneType, group, key, mode, dataLen := parseFrameHeader(rawData)
	
	// Extract data portion
	dataStart := 7
	dataEnd := dataStart + int(dataLen)
	data := rawData[dataStart:dataEnd]
	
	// Extract checksum (last byte)
	checksum := rawData[len(rawData)-1]
	
	return &Frame{
		STX:        rawData[0],
		Direction:  dir,
		LaneType:   laneType,
		Group:      group,
		Key:        key,
		Mode:       mode,
		DataLength: dataLen,
		Data:       data,
		Checksum:   checksum,
	}, nil
}

// parseDoorStatus interprets door status from data byte (internal use)
func parseDoorStatus(statusByte byte) string {
	switch statusByte {
	case 0x00:
		return "Door Status: Unknown"
	case 0x01:
		return "Door Status: Opened Inward"
	case 0x02:
		return "Door Status: Opened Outward"
	case 0x03:
		return "Door Status: Closed"
	case 0x05:
		return "Door Status: Blocked"
	default:
		return fmt.Sprintf("Door Status: Unknown (0x%02X)", statusByte)
	}
}

// parseFraudEvent interprets fraud event bits
func parseFraudEvent(eventByte byte) string {
	// Check if all bits are 0 (cleared state)
	if eventByte == 0x00 {
		return "Fraud Event: All Clear"
	}
	
	// Check individual bits
	if eventByte&0x01 != 0 {
		return "Fraud Event: Intrusion Entrance Detected"
	}
	if eventByte&0x02 != 0 {
		return "Fraud Event: Reverse Enter Detected"
	}
	if eventByte&0x04 != 0 {
		return "Fraud Event: Tailgating Detected"
	}
	if eventByte&0x08 != 0 {
		return "Fraud Event: Exit Area Intrusion Detected"
	}
	
	return fmt.Sprintf("Fraud Event: Unknown (0x%02X)", eventByte)
}

// parseTimeoutEvent interprets timeout event bits
func parseTimeoutEvent(eventByte byte) string {
	if eventByte&0x01 != 0 {
		return "Timeout Event: User Didn't Exit or Left Items"
	}
	if eventByte&0x02 != 0 {
		return "Timeout Event: User Not Through (Reverse Entry Timeout)"
	}
	
	return fmt.Sprintf("Timeout Event: Unknown (0x%02X)", eventByte)
}

// parseEmergencyEvent interprets emergency/power event bits
func parseEmergencyEvent(eventByte byte) string {
	// Check if all bits are 0 (normal state)
	if eventByte == 0x00 {
		return "Emergency: Normal State"
	}
	
	if eventByte&0x02 != 0 {
		return "Emergency: Remote Emergency Triggered"
	}
	if eventByte&0x04 != 0 {
		return "Emergency: Power Failure Detected"
	}
	
	return fmt.Sprintf("Emergency Event: Unknown (0x%02X)", eventByte)
}

// parseUserMovement interprets user movement bits
func parseUserMovement(eventByte byte) string {
	if eventByte&0x04 != 0 {
		return "User Movement: User Passed Through"
	}
	
	return fmt.Sprintf("User Movement: Unknown (0x%02X)", eventByte)
}

// InterpretFrame converts a parsed frame into human-readable event string (EXPORTED)
func InterpretFrame(frame *Frame) (string, error) {
	// Only process feedback frames (EPC to IPC)
	if frame.Direction != DirEPCToIPC {
		return "", fmt.Errorf("not a feedback frame (direction: 0x%02X)", frame.Direction)
	}
	
	// Interpret based on Key (message type)
	switch frame.Key {
	case KeyDoorStatus:
		// Door status: data[1] contains the status code
		if len(frame.Data) < 2 {
			return "", fmt.Errorf("door status data too short")
		}
		return parseDoorStatus(frame.Data[1]), nil
		
	case KeyUserMove:
		// User movement: data[0] contains the bit flags
		if len(frame.Data) < 1 {
			return "", fmt.Errorf("user movement data too short")
		}
		return parseUserMovement(frame.Data[0]), nil
		
	case KeyFraudEvent:
		// Fraud event: data[0] contains the bit flags
		if len(frame.Data) < 1 {
			return "", fmt.Errorf("fraud event data too short")
		}
		return parseFraudEvent(frame.Data[0]), nil
		
	case KeyTimeout:
		// Timeout event: data[0] contains the bit flags
		if len(frame.Data) < 1 {
			return "", fmt.Errorf("timeout event data too short")
		}
		return parseTimeoutEvent(frame.Data[0]), nil
		
	case KeyEmergency:
		// Emergency/power event: data[0] contains the bit flags
		if len(frame.Data) < 1 {
			return "", fmt.Errorf("emergency event data too short")
		}
		return parseEmergencyEvent(frame.Data[0]), nil
		
	default:
		return "", fmt.Errorf("unknown message type (key: 0x%02X)", frame.Key)
	}
}