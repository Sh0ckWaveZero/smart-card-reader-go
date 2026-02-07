package reader

import (
	"encoding/base64"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/ebfe/scard"
	"github.com/medcury/smart-card-reader-go/pkg/models"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// Reader handles smart card reading operations
type Reader struct {
	ctx        *scard.Context
	card       *scard.Card
	readerName string
}

// NewReader creates a new smart card reader instance
func NewReader() (*Reader, error) {
	ctx, err := scard.EstablishContext()
	if err != nil {
		return nil, fmt.Errorf("failed to establish context: %w", err)
	}

	return &Reader{ctx: ctx}, nil
}

// Close releases the smart card context
func (r *Reader) Close() {
	if r.card != nil {
		r.card.Disconnect(scard.ResetCard)
	}
	if r.ctx != nil {
		r.ctx.Release()
	}
}

// ListReaders returns available smart card readers
func (r *Reader) ListReaders() ([]string, error) {
	readers, err := r.ctx.ListReaders()
	if err != nil {
		return nil, fmt.Errorf("failed to list readers: %w", err)
	}
	return readers, nil
}

// WaitForCard waits for a card to be inserted
func (r *Reader) WaitForCard() (string, error) {
	readers, err := r.ListReaders()
	if err != nil {
		return "", err
	}

	if len(readers) == 0 {
		return "", fmt.Errorf("no smart card readers found")
	}

	// Use first available reader
	readerName := readers[0]
	r.readerName = readerName

	// Wait for card with timeout
	rs := []scard.ReaderState{
		{
			Reader:       readerName,
			CurrentState: scard.StateUnaware,
		},
	}

	for {
		err = r.ctx.GetStatusChange(rs, 1*time.Second)
		if err != nil {
			continue
		}

		if rs[0].EventState&scard.StatePresent != 0 {
			return readerName, nil
		}

		rs[0].CurrentState = rs[0].EventState
	}
}

// Connect connects to the card in the reader
func (r *Reader) Connect(readerName string) error {
	// Use ShareExclusive for better compatibility with macOS
	card, err := r.ctx.Connect(readerName, scard.ShareExclusive, scard.ProtocolAny)
	if err != nil {
		return fmt.Errorf("failed to connect to card: %w", err)
	}
	r.card = card
	r.readerName = readerName
	return nil
}

// Disconnect disconnects from the current card
func (r *Reader) Disconnect() {
	if r.card != nil {
		r.card.Disconnect(scard.LeaveCard)
		r.card = nil
	}
}

// IsCardPresent checks if a card is present in the specified reader
func (r *Reader) IsCardPresent(readerName string) bool {
	if readerName == "" {
		return false
	}

	rs := []scard.ReaderState{
		{
			Reader:       readerName,
			CurrentState: scard.StateUnaware,
		},
	}

	err := r.ctx.GetStatusChange(rs, 250*time.Millisecond)
	if err != nil {
		return false
	}

	// Logging detailed state for debugging
	// log.Printf("Reader State: %04X (Present: %t, Empty: %t, InUse: %t, Mute: %t)",
	// 	rs[0].EventState,
	// 	rs[0].EventState&scard.StatePresent != 0,
	// 	rs[0].EventState&scard.StateEmpty != 0,
	// 	rs[0].EventState&scard.StateInuse != 0,
	// 	rs[0].EventState&scard.StateMute != 0)

	isPresent := rs[0].EventState&scard.StatePresent != 0
	isEmpty := rs[0].EventState&scard.StateEmpty != 0

	// On some readers/OS, card might be flagged as Present but we should also check if it's NOT Empty
	return isPresent && !isEmpty
}

// ReadCard reads all data from Thai ID card
func (r *Reader) ReadCard() (*models.SmartCardData, error) {
	if r.card == nil {
		return nil, fmt.Errorf("no card connected")
	}

	// Select Thai ID Card applet
	_, err := r.transmit(ApduSelectThaiIDCard)
	if err != nil {
		return nil, fmt.Errorf("failed to select applet: %w", err)
	}

	data := &models.SmartCardData{}

	// Read Citizen ID
	cid, err := r.transmit(APDUCommands.CID)
	if err == nil {
		// Use simple string cleaning for CitizenID to ensure we don't strip digit sequences
		data.CitizenID = strings.TrimSpace(strings.ReplaceAll(string(cid), "\x00", ""))
	}

	// Read Thai Name
	thaiName, err := r.transmit(APDUCommands.ThaiName)
	if err == nil {
		parsed := r.parseThaiName(thaiName)
		data.TitleTH = parsed.title
		data.FirstNameTH = parsed.firstName
		data.LastNameTH = parsed.lastName
		data.FullNameTH = strings.TrimSpace(parsed.title + " " + parsed.firstName + " " + parsed.lastName)
	}

	// Read English Name
	engName, err := r.transmit(APDUCommands.EngName)
	if err == nil {
		parsed := r.parseEnglishName(engName)
		data.TitleEN = parsed.title
		data.FirstNameEN = parsed.firstName
		data.LastNameEN = parsed.lastName
		data.FullNameEN = strings.TrimSpace(parsed.title + " " + parsed.firstName + " " + parsed.lastName)
	}

	// Read Birth Date
	birthDate, err := r.transmit(APDUCommands.BirthDate)
	if err == nil {
		data.DateOfBirth = r.formatDate(birthDate)
	}

	// Read Gender
	gender, err := r.transmit(APDUCommands.Gender)
	if err == nil && len(gender) > 0 {
		if gender[0] == '1' {
			data.Gender = "male"
		} else {
			data.Gender = "female"
		}
	}

	// Read Religion
	// Note: Religion is not stored as a separate field in Thai ID cards
	// It may be embedded in address data or not available at all
	// religion, err := r.transmit(ApduReligion)
	// if err == nil {
	// 	data.Religion = cleanString(r.tis620ToUF8(religion))
	// }

	// Read Card Issuer
	issuer, err := r.transmit(APDUCommands.CardIssuer)
	if err == nil {
		data.CardIssuer = cleanString(r.tis620ToUTF8(issuer))
	}

	// Read Issue Date
	issueDate, err := r.transmit(APDUCommands.IssueDate)
	if err == nil {
		data.IssueDate = r.formatDate(issueDate)
	}

	// Read Expire Date (handle lifetime cards)
	expireDate, err := r.transmit(APDUCommands.ExpireDate)
	if err == nil {
		data.ExpireDate = r.formatExpireDate(expireDate)
	}

	// Read Address
	data.Address = r.readFullAddress()

	// Read Photo
	photoData := r.readPhoto()
	if len(photoData) > 0 {
		data.PhotoAsBase64Uri = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(photoData)
	}

	return data, nil
}

// transmit sends APDU command and returns response data
func (r *Reader) transmit(cmd []byte) ([]byte, error) {
	// log.Printf("TX: % X", cmd)
	rsp, err := r.card.Transmit(cmd)
	if err != nil {
		log.Printf("TX Error: %v", err)
		return nil, err
	}

	// Check response status (last 2 bytes should be 90 00 for success)
	if len(rsp) < 2 {
		log.Printf("RX Error: invalid response length")
		return nil, fmt.Errorf("invalid response")
	}

	// log.Printf("RX: % X", rsp)

	sw1 := rsp[len(rsp)-2]
	sw2 := rsp[len(rsp)-1]

	// Handle 61 XX - More data available (need GET RESPONSE)
	if sw1 == 0x61 {
		// log.Printf("Status 61 %02X: More data available, sending GET RESPONSE", sw2)
		// Send GET RESPONSE command
		getResponse := []byte{0x00, 0xC0, 0x00, 0x00, sw2}
		return r.transmit(getResponse)
	}

	// Success
	if sw1 == 0x90 && sw2 == 0x00 {
		// Return data without status bytes
		return rsp[:len(rsp)-2], nil
	}

	// Error
	log.Printf("RX Status Error: %02X %02X", sw1, sw2)
	return nil, fmt.Errorf("APDU error: %02X %02X", sw1, sw2)
}

type parsedName struct {
	title     string
	firstName string
	lastName  string
}

func (r *Reader) parseThaiName(data []byte) parsedName {
	text := r.tis620ToUTF8(data)
	parts := strings.Split(cleanString(text), "#")

	result := parsedName{}
	if len(parts) >= 1 {
		result.title = strings.TrimSpace(parts[0])
	}
	if len(parts) >= 2 {
		result.firstName = strings.TrimSpace(parts[1])
	}
	if len(parts) >= 4 {
		result.lastName = strings.TrimSpace(parts[3])
	} else if len(parts) >= 3 {
		result.lastName = strings.TrimSpace(parts[2])
	}

	return result
}

func (r *Reader) parseEnglishName(data []byte) parsedName {
	text := cleanString(string(data))
	parts := strings.Split(text, "#")

	result := parsedName{}
	if len(parts) >= 1 {
		result.title = strings.TrimSpace(parts[0])
	}
	if len(parts) >= 2 {
		result.firstName = strings.TrimSpace(parts[1])
	}
	if len(parts) >= 4 {
		result.lastName = strings.TrimSpace(parts[3])
	} else if len(parts) >= 3 {
		result.lastName = strings.TrimSpace(parts[2])
	}

	return result
}

func (r *Reader) formatDate(data []byte) string {
	dateStr := cleanString(string(data))
	if len(dateStr) != 8 {
		return dateStr
	}

	// Convert from YYYYMMDD to DD/MM/YYYY
	year := dateStr[0:4]
	month := dateStr[4:6]
	day := dateStr[6:8]

	return fmt.Sprintf("%s/%s/%s", day, month, year)
}

func (r *Reader) formatExpireDate(data []byte) string {
	dateStr := cleanString(string(data))

	// Handle lifetime cards (บัตรตลอดชีพ)
	// For people aged 70+, the expiry date shows as 99999999 or similar special value
	if dateStr == "99999999" || dateStr == "" || strings.TrimSpace(dateStr) == "" {
		return "ตลอดชีพ"
	}

	return r.formatDate(data)
}

func (r *Reader) readFullAddress() string {
	var addressParts []string
	for _, cmd := range GetAddressCommands() {
		data, err := r.transmit(cmd)
		if err == nil {
			part := cleanString(r.tis620ToUTF8(data))
			if part != "" {
				addressParts = append(addressParts, part)
			}
		}
	}

	// Join and format address
	fullAddress := strings.Join(addressParts, " ")
	// Replace # separators with spaces
	fullAddress = strings.ReplaceAll(fullAddress, "#", " ")
	// Clean up multiple spaces
	for strings.Contains(fullAddress, "  ") {
		fullAddress = strings.ReplaceAll(fullAddress, "  ", " ")
	}

	return strings.TrimSpace(fullAddress)
}

func (r *Reader) readPhoto() []byte {
	var photoData []byte
	commands := GetPhotoCommands()

	for _, cmd := range commands {
		data, err := r.transmit(cmd)
		if err != nil {
			break
		}
		photoData = append(photoData, data...)

		// Check for JPEG end marker
		if len(photoData) >= 2 {
			if photoData[len(photoData)-2] == 0xFF && photoData[len(photoData)-1] == 0xD9 {
				break
			}
		}
	}

	// Verify JPEG header
	if len(photoData) > 3 && photoData[0] == 0xFF && photoData[1] == 0xD8 {
		return photoData
	}

	return nil
}

// tis620ToUTF8 converts TIS-620 (Thai encoding) to UTF-8
// TIS-620 is essentially the same as Windows-874 for Thai characters
func (r *Reader) tis620ToUTF8(data []byte) string {
	// Use Windows-874 decoder which is compatible with TIS-620
	decoder := charmap.Windows874.NewDecoder()
	result, _, err := transform.Bytes(decoder, data)
	if err != nil {
		log.Printf("Warning: TIS-620 decode error: %v", err)
		return string(data)
	}
	return string(result)
}

// cleanString removes null bytes, non-printable characters, and trims whitespace
func cleanString(s string) string {
	// Remove null bytes
	s = strings.ReplaceAll(s, "\x00", "")

	// Convert to runes for proper Thai character handling
	runes := []rune(s)
	var result []rune
	digitCount := 0

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// Check if this is a valid character
		isValid := (r >= 32 && r <= 126) || // ASCII printable
			(r >= 0x0E00 && r <= 0x0E7F) || // Thai
			r == '\n' || r == '\r' || r == '\t' // Whitespace

		if !isValid {
			// Found invalid character - stop here
			break
		}

		// Track consecutive digits
		if r >= '0' && r <= '9' {
			digitCount++
			// Thai addresses don't have more than 10 consecutive digits
			if digitCount > 10 {
				// Backtrack to remove the digit sequence
				for len(result) > 0 && result[len(result)-1] >= '0' && result[len(result)-1] <= '9' {
					result = result[:len(result)-1]
				}
				break
			}
		} else {
			digitCount = 0
		}

		// Stop at space followed by lowercase English letter
		// Thai addresses don't have this pattern
		if r == ' ' && i+1 < len(runes) {
			next := runes[i+1]
			if next >= 'a' && next <= 'z' {
				// This is likely garbage data
				break
			}
		}

		result = append(result, r)
	}

	s = string(result)

	// Remove # padding at the end
	s = strings.TrimRight(s, "#")

	// Clean up multiple spaces
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}

	// Trim whitespace
	return strings.TrimSpace(s)
}
