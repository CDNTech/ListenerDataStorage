package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

var compileDate = ""
const version = "1.00"

type listenerRecord struct  {
	serial string
	lastSeen string
	timeFromLastSeen string
	lastSeenSource string
	subscribedToCommandTopic string
	online string
}

// copyFile copies the contents of the file named src to the file named dst.
func copyFile(src, dst string) error {
	// Open the source file
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close() // Ensure the source file is closed

	// Create the destination file
	destinationFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destinationFile.Close() // Ensure the destination file is closed

	// Copy the content from source to destination
	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	// Flush file metadata to disk (optional, but good practice for data integrity)
	err = destinationFile.Sync()
	if err != nil {
		return fmt.Errorf("failed to sync destination file: %w", err)
	}

	return nil
}


func main() {
	fmt.Printf("Starting importPosiverseListenerData, version %s compiled on %s\n", version, compileDate)
	// Make copies of data files
	snxsrc := "SNX.json"
	snxdst := "SNXold.json"
	err := copyFile(snxsrc, snxdst)
	if err != nil {
		log.Fatalf("Error copying file %s: %v", snxsrc, err)
	}
	fmt.Printf("File '%s' copied successfully to '%s'.\n", snxsrc, snxdst)

	posisrc := "POSI.json"
	posidst := "POSIold.json"
	err = copyFile(posisrc, posidst)
	if err != nil {
		log.Fatalf("Error copying file %s: %v", posisrc, err)
	}
	fmt.Printf("File '%s' copied successfully to '%s'.\n", posisrc, posidst)


	// Open data files
	// Load SNX file to map of struct
	// Load SNX update file - parse line-by-line to struct, check if exists, update if so, append if not
	// Write out SNX data file.
	// Load POSI file to map of struct
	// Load POSI update file - parse line-by-line to struct, check if exists, update if so, append if not
	// Write out POSI data file.

}