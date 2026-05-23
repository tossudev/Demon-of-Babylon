package main

import (
	"fmt"
	"log"
	"os"
	//"strings"

	"github.com/google/gousb"
)


func main() {
	fmt.Println("Start program")
	// Initialize a new Context.
	ctx := gousb.NewContext()
	defer ctx.Close()

	// Open any device with a given VID/PID using a convenience function.
	dev, err := ctx.OpenDeviceWithVIDPID(0x0416, 0x5011)
	if err != nil {
		log.Fatalf("Could not open a device: %v", err)
	}
	defer dev.Close()

	err = dev.SetAutoDetach(true)
	if err != nil {
		fmt.Println("dev.SetAutoDetach(true) failed!")
	}

	// Claim the default interface using a convenience function.
	// The default interface is always #0 alt #0 in the currently active
	// config.
	intf, done, err := dev.DefaultInterface()
	if err != nil {
		log.Fatalf("%s.DefaultInterface(): %v", dev, err)
	}
	defer done()

	// Open an OUT endpoint.
	ep, err := intf.OutEndpoint(1)
	if err != nil {
		log.Fatalf("%s.OutEndpoint(1): %v", intf, err)
	}

	// Generate some data to write.
	data := readFile("testprint")

	/*
	for line := range strings.Lines(data) {
		e.W
	}
	*/

	// Write data to the USB device.
	ep.Write(data)
	
	ep.Write(AddLines(6))
	ep.Write(Cut())

	fmt.Println("Program exited successfully")
}


func readFile(path string) []byte {
	_, err := os.Stat(path)
	if err != nil {
		fmt.Println(path, "does not exist!")
	}

	data, err2 := os.ReadFile(path)
	if err != nil {
		fmt.Println("ERR reading file:", path, err2)
	}

	return data
}
