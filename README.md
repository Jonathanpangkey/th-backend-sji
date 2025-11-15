# Simple Test Repository

A collection of Go-based implementations focusing on data structures and communication protocols.

## Components

### Data Structure Implementation
Implementation of fundamental data structures in Go, featuring a Circular Queue with fixed capacity. The queue supports standard operations like enqueue, dequeue, and peek with O(1) time complexity.

### Serial Port Communication
A robust testing framework for serial communication protocols, consisting of:
- **SDK**: A Go-based interface for serial port communication
- **Virtual Device Simulator**: Enables testing without physical hardware
- **Client Application**: Demonstrates SDK usage and implements communication patterns

## Development

### Prerequisites
- Go 1.x
- Docker and Docker Compose

### Run App

#### Data Structure
```bash
# Run tests for the circular queue implementation
cd data-structure
go test -v ./...

# Run the main program
go run main.go
```

#### Serial Communication Components
```bash
# Start all components using Docker Compose
docker-compose up --build

# This will:
# 1. Build and start the virtual device simulator
# 2. Create virtual serial ports for testing
# 3. Launch the serial-app with the SDK implementation
```