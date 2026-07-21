# Reset MacBook Magic TrackPad

A command-line utility written in Go to reset USB-connected Apple Magic Trackpads on macOS.

## Background

When an Apple Magic Trackpad remains connected to a computer via USB for an extended period, 
it can gradually suffer from input latency or become unresponsive. 
Physically unplugging and reconnecting the cable resolves the issue and restores normal responsiveness.

This utility automates that recovery process by sending a hardware-level USB reset signal 
(`libusb_reset_device`) directly to the trackpad. It forces the system to re-enumerate the device, 
achieving the same effect as a physical re-plug without touching the cable.

## Prerequisites

* macOS
* `libusb` library installed (`brew install libusb`)
* Go 1.18 or higher

## Usage

```bash
go build -o reset-trackpad main.go
./reset-trackpad
```

## License

MIT