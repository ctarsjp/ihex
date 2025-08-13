package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/marcinbor85/gohex"
)

const version = "1.0.1"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version", "-v", "--version":
		fmt.Printf("ihex v%s\n", version)
		return
	case "add":
		if len(os.Args) < 7 {
			exitWithError("insufficient arguments for add command")
		}
		handleCommand(os.Args[2:], false)
	case "patch":
		if len(os.Args) < 7 {
			exitWithError("insufficient arguments for patch command")
		}
		handleCommand(os.Args[2:], true)
	default:
		exitWithError(fmt.Sprintf("unknown command '%s'", os.Args[1]))
	}
}

func printUsage() {
	fmt.Printf("ihex v%s - Intel HEX manipulator\n\n", version)
	fmt.Println("Usage:")
	fmt.Println("  ihex add <input.hex> <address> <bytes> -o <output.hex>")
	fmt.Println("  ihex patch <input.hex> <address> <bytes> -o <output.hex>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  add    - Add new data at address (fails if data already exists or overlaps)")
	fmt.Println("  patch  - Replace existing data at address (fails if data doesn't exist)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  ihex add input.hex 0x1000 A1B2C3 -o output.hex")
	fmt.Println(`  ihex patch app.hex 4096 "A1 B2 C3" -o out.hex`)
	fmt.Println(`  ihex add fw.hex 0x1000 "0xA1,0xB2,0xC3" -o out.hex`)
	fmt.Println()
	fmt.Println("Notes:")
	fmt.Println("  - <address> is absolute (0x... or decimal).")
	fmt.Println(`  - <bytes> accepts "A1B2C3", "A1 B2 C3", "0xA1,0xB2,0xC3", "a1:b2:c3".`)
}

func exitWithError(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	printUsage()
	os.Exit(1)
}

func handleCommand(args []string, isPatch bool) {
	if len(args) < 5 || args[3] != "-o" {
		cmdName := "add"
		if isPatch {
			cmdName = "patch"
		}
		exitWithError(fmt.Sprintf("invalid %s command syntax", cmdName))
	}

	inputFile := args[0]
	outputFile := args[4]

	address, err := parseAddress(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing address: %v\n", err)
		os.Exit(1)
	}

	dataBytes, err := parseBytes(args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing bytes: %v\n", err)
		os.Exit(1)
	}

	memory := loadHexFile(inputFile)

	if isPatch {
		if !hasCompleteDataInRange(memory, address, uint32(len(dataBytes))) {
			fmt.Fprintf(os.Stderr, "Error: no existing data at address 0x%X with size %d bytes\n",
				address, len(dataBytes))
			os.Exit(1)
		}
	} else {
		if hasDataInRange(memory, address, uint32(len(dataBytes))) {
			fmt.Fprintf(os.Stderr, "Error: data already exists or overlaps at address 0x%X (size: %d bytes)\n",
				address, len(dataBytes))
			os.Exit(1)
		}
	}

	memory.SetBinary(address, dataBytes)
	saveHexFile(memory, outputFile)

	action := "added"
	preposition := "to"
	if isPatch {
		action = "patched"
		preposition = "in"
	}
	fmt.Printf("Successfully %s %d bytes at address 0x%X %s %s\n",
		action, len(dataBytes), address, preposition, outputFile)
}

func loadHexFile(filename string) *gohex.Memory {
	memory := gohex.NewMemory()

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	if err := memory.ParseIntelHex(file); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing Intel HEX file: %v\n", err)
		os.Exit(1)
	}

	return memory
}

func saveHexFile(memory *gohex.Memory, filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	if err := memory.DumpIntelHex(file, 16); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing Intel HEX file: %v\n", err)
		os.Exit(1)
	}
}

func hasDataInRange(memory *gohex.Memory, address, size uint32) bool {
	segments := memory.GetDataSegments()
	endAddr := address + size - 1

	for _, segment := range segments {
		segEnd := segment.Address + uint32(len(segment.Data)) - 1

		if (address >= segment.Address && address <= segEnd) ||
			(endAddr >= segment.Address && endAddr <= segEnd) ||
			(address <= segment.Address && endAddr >= segEnd) {
			return true
		}
	}
	return false
}

func hasCompleteDataInRange(memory *gohex.Memory, address, size uint32) bool {
	segments := memory.GetDataSegments()
	endAddr := address + size - 1

	for _, segment := range segments {
		segEnd := segment.Address + uint32(len(segment.Data)) - 1

		if address >= segment.Address && endAddr <= segEnd {
			return true
		}
	}
	return false
}

func parseAddress(s string) (uint32, error) {
	s = strings.TrimSpace(s)

	if strings.HasPrefix(strings.ToLower(s), "0x") {
		addr, err := strconv.ParseUint(s[2:], 16, 32)
		return uint32(addr), err
	}

	addr, err := strconv.ParseUint(s, 10, 32)
	return uint32(addr), err
}

func parseBytes(s string) ([]byte, error) {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "0x", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, ":", "")
	s = strings.ReplaceAll(s, " ", "")

	return hex.DecodeString(s)
}
