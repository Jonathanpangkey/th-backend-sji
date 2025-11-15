# Serial Port Communication SDK

Go SDK for serial communication with gate control systems (EPC/IPC protocol).

## Overview

This project implements:
1. **Serial Port SDK**: Full binary protocol implementation for gate device communication
2. **Circular Queue**: Fixed-capacity FIFO data structure
3. **Virtual Device Simulator**: Mock device for testing without hardware

## Features

- Serial port communication (115200 baud, 8-N-1)
- Binary protocol parsing with XOR checksum validation
- Support for 5 message types:
  - Door Status (Unknown, Opened Inward/Outward, Closed, Blocked)
  - User Movement (Passed Through)
  - Fraud Events (Intrusion, Tailgating, Reverse Entry, Exit Area)
  - Timeout Events (User Didn't Exit, User Not Through)
  - Emergency/Power (Emergency Triggered, Power Failure)
- Circular Queue with O(1) operations
- Comprehensive error handling
- Virtual serial port simulation

## Project Structure

```
.
├── data-structure/
│   ├── circular_queue.go       # Circular queue implementation
│   ├── circular_queue_test.go  # Unit tests
│   └── main.go                 # Example usage
├── serial-app/
│   ├── sdk/
│   │   ├── protocol.go         # Protocol parsing & validation
│   │   └── sdk.go              # Main SDK interface
│   └── main.go                 # Demo application
├── virtual-device/
│   └── main.go                 # Mock device simulator
├── go.mod                      # Go module dependencies
└── README.md                   # This file
```

## Quick Start

### Prerequisites

- Go 1.23 or higher
- `socat` for virtual serial ports (MacOS/Linux)

```bash
# Install socat (MacOS)
brew install socat

# Verify Go installation
go version
```

### Installation

```bash
# Clone repository
git clone https://github.com/YOUR_USERNAME/th-backend-sji.git
cd th-backend-sji

# Install dependencies
go mod download
```

### Running the Application

#### Step 1: Create Virtual Serial Port Pair

```bash
# Terminal 1 - Create virtual ports
socat -d -d pty,raw,echo=0 pty,raw,echo=0
```

**Output example:**
```
2025/11/12 13:00:00 PTY is /dev/ttys005
2025/11/12 13:00:00 PTY is /dev/ttys006
```

**Note the two port names** You'll use them in next steps.

#### Step 2: Start Virtual Device

```bash
# Terminal 2 - Virtual Device
cd virtual-device

# Edit main.go line 15: Set Name to FIRST port
# Name: "/dev/ttys005"

go run main.go
```

**Expected output:**
```
Virtual device started. Press Ctrl+C to stop.
Starting to send mock data...
Sent message 1 (9 bytes): 02 02 FF 50 25 01 01 01 8B
```

#### Step 3: Start Serial Application

```bash
# Terminal 3 - Serial App
cd serial-app

# Edit main.go line 14: Set port to SECOND port
# sdk.New("/dev/ttys006")

go run main.go
```

**Expected output:**
```
Successfully connected to /dev/ttys006
Event: Fraud Event: Intrusion Entrance Detected
Event: Fraud Event: All Clear
Event: Fraud Event: Exit Area Intrusion Detected
Event: Door Status: Opened Outward
Event: User Movement: User Passed Through
Event: Emergency: Power Failure Detected
...
```

**Stop with:** `Ctrl+C` in each terminal

## Testing

### Circular Queue Tests

```bash
cd data-structure
go test -v
```

**Expected output:**
```
=== RUN   TestNewCircularQueue
--- PASS: TestNewCircularQueue (0.00s)
=== RUN   TestEnqueueDequeue
--- PASS: TestEnqueueDequeue (0.00s)
=== RUN   TestCircularBehavior
--- PASS: TestCircularBehavior (0.00s)
PASS
ok      th-backend-sji/data-structure    0.123s
```

## Protocol Documentation

### Frame Structure

```
[STX][Direction][LaneType][Group][Key][Mode][DataLength][Data...][Checksum]
  1      1         1        1     1    1        1         N        1   (bytes)
```

| Field | Size | Description | Values |
|-------|------|-------------|--------|
| STX | 1 | Start of text marker | Always `0x02` |
| Direction | 1 | Message direction | `0x01`: IPC→EPC, `0x02`: EPC→IPC |
| LaneType | 1 | Gate identifier | Various |
| Group | 1 | Internal grouping | Various |
| Key | 1 | Message type | `0x15`, `0x21`, `0x25`, `0x27`, `0x23` |
| Mode | 1 | Processing flags | Various |
| DataLength | 1 | Data payload size | 0-120 bytes |
| Data | N | Message payload | Variable |
| Checksum | 1 | XOR validation | XOR of all previous bytes |

### Message Types

#### Door Status (Key 0x15)
```
Status Code: data[1]
  0: Unknown
  1: Opened Inward
  2: Opened Outward
  3: Closed
  5: Blocked
```

## Architecture

### SDK Design

```
┌─────────────────────────────────────────┐
│           Client Application            │
└──────────────┬──────────────────────────┘
               │
               │ ReceiveEvent()
               │ Close()
               ▼
┌─────────────────────────────────────────┐
│          SDK (sdk.go)                   │
│  - Connection Management                │
│  - Frame Reading                        │
│  - Error Handling                       │
└──────────────┬──────────────────────────┘
               │
               │ ParseFrame()
               │ InterpretFrame()
               ▼
┌─────────────────────────────────────────┐
│       Protocol Parser (protocol.go)     │
│  - Frame Validation                     │
│  - Checksum Verification                │
│  - Message Interpretation               │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│          Serial Port                    │
└─────────────────────────────────────────┘
```

### Error Handling

The SDK handles:
- Invalid STX markers
- Checksum mismatches
- Frame length validation
- Serial port timeouts
- Malformed data
- Connection errors
