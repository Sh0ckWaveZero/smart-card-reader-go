package reader

// APDU commands for Thai National ID Card

// SELECT APDU for Thai ID Card applet
var ApduSelectThaiIDCard = []byte{0x00, 0xA4, 0x04, 0x00, 0x08, 0xA0, 0x00, 0x00, 0x00, 0x54, 0x48, 0x00, 0x01}

// APDU command structure for reading data
// Format: CLA INS P1(high) P2(low) Lc offset(2bytes) Le(length)
func buildReadCommand(offsetHigh, offsetLow byte, length byte) []byte {
	return []byte{0x80, 0xB0, offsetHigh, offsetLow, 0x02, 0x00, length}
}

// APDUCommands contains all APDU commands for reading Thai ID card data
var APDUCommands = struct {
	CID        []byte
	ThaiName   []byte
	EngName    []byte
	BirthDate  []byte
	Gender     []byte
	CardIssuer []byte
	IssueDate  []byte
	ExpireDate []byte
	Address    []byte
}{
	CID:        buildReadCommand(0x00, 0x04, 0x0D), // 13 bytes - Citizen ID
	ThaiName:   buildReadCommand(0x00, 0x11, 0x64), // 100 bytes - Thai full name
	EngName:    buildReadCommand(0x00, 0x75, 0x64), // 100 bytes - English full name
	BirthDate:  buildReadCommand(0x00, 0xD9, 0x08), // 8 bytes - YYYYMMDD
	Gender:     buildReadCommand(0x00, 0xE1, 0x01), // 1 byte - 1=male, 2=female
	CardIssuer: buildReadCommand(0x00, 0xF6, 0x64), // 100 bytes - Card issuer
	IssueDate:  buildReadCommand(0x01, 0x67, 0x08), // 8 bytes - YYYYMMDD
	ExpireDate: buildReadCommand(0x01, 0x6F, 0x08), // 8 bytes - YYYYMMDD or 99999999 for lifetime
	Address:    buildReadCommand(0x15, 0x79, 0x64), // 100 bytes - Address (first part)
}

// Photo APDU commands - Photo is split into multiple parts
// Photo total size: approximately 2000-3000 bytes
func GetPhotoCommands() [][]byte {
	var commands [][]byte
	// Photo starts at offset 0x017B and spans multiple blocks
	// Read in 255-byte chunks (0xFF)
	offsets := []struct {
		high, low byte
	}{
		{0x01, 0x7B}, // Block 1
		{0x02, 0x7A}, // Block 2
		{0x03, 0x79}, // Block 3
		{0x04, 0x78}, // Block 4
		{0x05, 0x77}, // Block 5
		{0x06, 0x76}, // Block 6
		{0x07, 0x75}, // Block 7
		{0x08, 0x74}, // Block 8
		{0x09, 0x73}, // Block 9
		{0x0A, 0x72}, // Block 10
		{0x0B, 0x71}, // Block 11
		{0x0C, 0x70}, // Block 12
		{0x0D, 0x6F}, // Block 13
		{0x0E, 0x6E}, // Block 14
		{0x0F, 0x6D}, // Block 15
		{0x10, 0x6C}, // Block 16
		{0x11, 0x6B}, // Block 17
		{0x12, 0x6A}, // Block 18
		{0x13, 0x69}, // Block 19
		{0x14, 0x68}, // Block 20
	}

	for _, offset := range offsets {
		commands = append(commands, buildReadCommand(offset.high, offset.low, 0xFF))
	}

	return commands
}

// Religion APDU - Religion field in Thai ID card
var ApduReligion = buildReadCommand(0x01, 0x5F, 0x14) // 20 bytes - Religion at offset 0x015F

// Address parts for complete address
func GetAddressCommands() [][]byte {
	return [][]byte{
		buildReadCommand(0x15, 0x79, 0x64), // Address part 1 (100 bytes)
		buildReadCommand(0x15, 0xDD, 0x64), // Address part 2 (100 bytes)
		buildReadCommand(0x16, 0x41, 0x64), // Address part 3 (100 bytes)
	}
}
