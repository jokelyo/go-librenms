# go-librenms

A Go client library for interacting with the LibreNMS API.

## Installation

To use this library, you can import it into your Go project:

```go
import "github.com/jokelyo/go-librenms"
```

Then, run `go get` to download and install the package:

```bash
go get github.com/jokelyo/go-librenms
```

## Example Usage

Here's a basic example of how to use the library to create a new LibreNMS client and get a device:

```go
package main

import (
	"fmt"
	"log"

	"github.com/jokelyo/go-librenms"
)

func main() {
	// Replace with your LibreNMS API URL and token
	baseURL := "https://your-librenms-instance.com/"
	token := "YOUR_API_TOKEN"

	// Create a new LibreNMS client
	client, err := librenms.New(baseURL, token)
	if err != nil {
		log.Fatalf("Error creating LibreNMS client: %v", err)
	}

	// Get a device by its hostname or ID
	// Replace "device-hostname-or-id" with the actual hostname or ID
	deviceIdentifier := "device-hostname-or-id"
	deviceResp, err := client.GetDevice(deviceIdentifier)
	if err != nil {
		log.Fatalf("Error getting device: %v", err)
	}

	// Print device information
	if len(deviceResp.Devices) > 0 {
		fmt.Printf("Device ID: %d\n", deviceResp.Devices[0].DeviceID)
		fmt.Printf("Hostname: %s\n", deviceResp.Devices[0].Hostname)
		fmt.Printf("OS: %s\n", deviceResp.Devices[0].OS)
	} else {
		fmt.Println("No device found.")
	}
}
```

### Creating a Device Example

Here's an example of how to create a new device in LibreNMS:

```go
// Initialize the device creation request
deviceCreateReq := &librenms.DeviceCreateRequest{
    Hostname:      "192.168.1.10",
    DisplayTemplate: "My New Router",
    SNMPCommunity: "public",
    SNMPVersion:   "v2c",
}

// Create the device
deviceResp, err := client.CreateDevice(deviceCreateReq)
if err != nil {
    log.Fatalf("Error creating device: %v", err)
}

// Handle the response
fmt.Printf("Device created successfully! Device ID: %d\n", deviceResp.Devices[0].DeviceID)
fmt.Printf("Hostname: %s\n", deviceResp.Devices[0].Hostname)
```


## Releasing

Releases are managed by [release-please](https://github.com/googleapis/release-please).

1. Merge changes to `main` using [Conventional Commits](https://www.conventionalcommits.org/) in the commit (squash-merge PR) title, e.g. `feat: add ports endpoints` or `fix: handle string device_id`. `feat` bumps the minor version, `fix` and `deps` bump the patch version, and `feat!`/`BREAKING CHANGE` bumps the minor version while we are pre-1.0.
2. release-please opens (and keeps updated) a `chore(main): release X.Y.Z` PR that bumps `CHANGELOG.md` and `.release-please-manifest.json`.
3. Merging that PR tags the commit `vX.Y.Z` and publishes a GitHub release with the generated notes.
