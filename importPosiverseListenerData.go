package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

var compileDate = ""

const version = "1.01"

type listenerRecord struct {
	Serial                   string `json:"serial"`
	LastSeen                 string `json:"lastSeen"`
	TimeFromLastSeen         string `json:"timeFromLastSeen"`
	LastSeenSource           string `json:"lastSeenSource"`
	SubscribedToCommandTopic bool   `json:"subscribedToCommandTopic"`
	Online                   bool   `json:"online"`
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

	// Force it here anyways despite the defer
	sourceFile.Close()
	destinationFile.Close()

	return nil
}

// Read in JSON stream
func processJSONStream(src string, mymap map[string]listenerRecord) error {
	// Open the file
	file, err := os.Open(src)
	// Check for a successful open
	if err != nil {
		log.Fatal("Couldn't open file for reading", src, err)
	}

	// Ensure the file gets closed when done
	defer file.Close()

	// Set up handlers for processing
	input := bufio.NewReader(file)
	decoder := json.NewDecoder(input)

	// Read the opening bracket if it's a standard JSON array
	t, err := decoder.Token()
	if err != nil {
		file.Close()
		return err
	}
	if d, ok := t.(json.Delim); !ok || d.String() != "[" {
		fmt.Println("Assuming NDJSON format or single object")
	}

	// Loop through the records
	counter := 0
	for decoder.More() {
		counter++
		var record listenerRecord
		// Decode one record at a time
		err := decoder.Decode(&record)
		if err != nil {
			file.Close()
			return err
		}
		// Add to the map
		mymap[record.Serial] = record
		// DEBUG
		// fmt.Printf("Found serial: '%s'\n", record.Serial)
	}
	fmt.Printf("Decoded %d records from file '%s'\n", counter, src)

	// Close it explicitly, despite the defer
	file.Close()
	return nil
}

// Write out file
func writeLog(dst string, mymap map[string]listenerRecord) { // Note that maps pass by value, but in this case we are only reading, so moot
	// Open the file
	file, err := os.Create(dst)
	// Check for a successful open
	if err != nil {
		log.Fatal("Couldn't open file for writing", dst, err)
	}

	// Ensure the file gets closed when done
	defer file.Close()

	// Set up the writer to write the file line-by-line
	writer := bufio.NewWriter(file)
	counter := 0
	// Write the beginning of the array
	_, err = writer.WriteString("[")
	if err != nil {
		log.Fatal("Couldn't write beginning of JSON array", err)
	}
	for _, line := range mymap {
		counter++
		jsonLine, err := json.Marshal(line)
		if err != nil {
			log.Fatal("Couldn't convert map entry to JSON", err)
		}
		if counter != len(mymap) {
			jsonLine = append(jsonLine, byte(','))
		}
		_, err = writer.WriteString(string(jsonLine))
		if err != nil {
			log.Fatal("Couldn't write JSON line", err)
		}
	}
	_, err = writer.WriteString("]")
	if err != nil {
		log.Fatal("Couldn't write end of JSON array", err)
	}

	// Flush the file data to disk
	err = writer.Flush()
	if err != nil {
		log.Fatal("Couldn't flush file with err", dst, err)
	}
	// Flush file metadata to disk (optional, but good practice for data integrity)
	err = file.Sync()
	if err != nil {
		log.Fatal("Couldn't sync file with err", dst, err)
	}
	// Force it just to be sure
	file.Close()

	fmt.Printf("Wrote %d records to the file %s ok\n", counter, dst)
}

func main() {
	fmt.Printf("Starting importPosiverseListenerData, version %s compiled on %s\n", version, compileDate)

	// Make copies of existing SNX data files
	snxsrc := "SNX.json"
	snxdst := "SNXold.json"
	err := copyFile(snxsrc, snxdst)
	if err != nil {
		log.Fatalf("Error copying file %s: %v", snxsrc, err)
	}
	fmt.Printf("File '%s' copied successfully to '%s'.\n", snxsrc, snxdst)

	// Make copies of existing Posiverse data files
	posisrc := "POSI.json"
	posidst := "POSIold.json"
	err = copyFile(posisrc, posidst)
	if err != nil {
		log.Fatalf("Error copying file %s: %v", posisrc, err)
	}
	fmt.Printf("File '%s' copied successfully to '%s'.\n", posisrc, posidst)

	// Do the SNX collection
	snxm := make(map[string]listenerRecord)
	// Load existing SNX file to map of struct
	err = processJSONStream(snxsrc, snxm)
	if err != nil {
		log.Fatal("Error parsing JSON Stream for SNX Original", err)
	}
	fmt.Printf("The SNX map now contains %d items\n", len(snxm))
	// Load SNX update file - parse line-by-line to struct, check if exists, update if so, append if not
	snxnewsrc := "SNXNew.json"
	err = processJSONStream(snxnewsrc, snxm)
	if err != nil {
		log.Fatal("Error parsing JSON Stream for SNX update", err)
	}
	fmt.Printf("The SNX map now contains %d items\n", len(snxm))
	// Write out SNX data file.
	writeLog(snxsrc, snxm)

	// Load POSI file to map of struct
	posim := make(map[string]listenerRecord)
	// Load existing Posiverse file to map of struct
	err = processJSONStream(posisrc, posim)
	if err != nil {
		log.Fatal("Error parsing JSON Stream for Posiverse Original", err)
	}
	fmt.Printf("The Posiverse map now contains %d items\n", len(posim))
	// Load POSI update file - parse line-by-line to struct, check if exists, update if so, append if not
	posinewsrc := "POSINew.json"
	err = processJSONStream(posinewsrc, posim)
	if err != nil {
		log.Fatal("Error parsing JSON Stream for Posiverse update", err)
	}
	fmt.Printf("The Posiverse map now contains %d items\n", len(posim))
	// Write out POSI data file.
	writeLog(posisrc, posim)
	fmt.Printf("Done updating the data files")
}
