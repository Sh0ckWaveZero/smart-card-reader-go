# Thai Smart Card Reader Service using Go

![Architecture](smart_card_reader_architecture.png)

A high-performance Golang application that reads Thai National ID Cards via PC/SC and broadcasts data to web clients using WebSockets.

## Features

- **Real-time Reading**: Automatically detects card insertion and reads data within seconds.
- **WebSocket Broadcast**: Pushes JSON data to `ws://localhost:8182/ws` immediately upon reading.
- **Full Data Support**: Reads all fields including Citizen ID, Thai/English Names, Address, Birth Date, and Photo.
- **Photo Support**: Extracts and converts the cardholder's photo to a Base64 JPEG data URI.
- **Thai Encoding**: Correctly handles TIS-620 to UTF-8 conversion for proper Thai text display.
- **Robust Cleaning**: Intelligent data cleaning to remove trailing garbage characters from legacy card fields.
- **Cross-Platform**: Works on macOS (Intel/M1/M2), Windows, and Linux.

## Prerequisites

- **Go**: Version 1.22 or higher
- **Smart Card Reader**: Any PC/SC compatible reader (e.g., generic EMV reader)
- **Drivers**: Ensure your smart card reader drivers are installed.

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd smart-card-reader-go
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Run the service**
   ```bash
   go run main.go
   ```

   You should see output similar to:
   ```text
   Starting Smart Card Reader...
   WebSocket server started on :8182
   Monitoring loop started, searching for smart card readers...
   >>> Found 1 reader(s): [Generic EMV Smartcard Reader]
   ```

## Usage

### Connecting via WebSocket

The service exposes a WebSocket endpoint at `ws://localhost:8182/ws`.

**JavaScript Example:**

```javascript
const ws = new WebSocket('ws://localhost:8182/ws');

ws.onopen = () => {
    console.log('Connected to Smart Card Reader');
};

ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    
    if (message.event === 'card-data') {
        const cardData = message.data;
        console.log('Citizen ID:', cardData.citizenID);
        console.log('Name:', cardData.fullNameTH);
        console.log('Photo:', cardData.photoAsBase64Uri);
    } else if (message.event === 'card-inserted') {
        console.log('Card inserted, reading...');
    } else if (message.event === 'card-removed') {
        console.log('Card removed');
    }
};
```

### Data Structure

The JSON payload structure for `card-data` events:

```json
{
  "event": "card-data",
  "data": {
    "citizenID": "1123456789012",
    "titleTH": "นาย",
    "firstNameTH": "สมชาย",
    "lastNameTH": "ใจดี",
    "fullNameTH": "นาย สมชาย ใจดี",
    "fullNameEN": "Mr. Somchai Jaidee",
    "dateOfBirth": "21/10/2532",
    "gender": "male",
    "address": "123/45 หมู่ที่ 1 ตำบลลาดยาว อำเภอจตุจักร จังหวัดกรุงเทพมหานคร",
    "issueDate": "21/01/2564",
    "expireDate": "20/10/2572",
    "cardIssuer": "เจ้าพนักงานออกบัตรฯ",
    "photoAsBase64Uri": "data:image/jpeg;base64,/9j/4AAQSkZJRg..."
  }
}
```

## Troubleshooting

### macOS "No smart card inserted" Error

On macOS, the system `CryptoTokenKit` service aggressively locks smart card readers, preventing other applications from accessing them.

**Solution:**
Temporarily stop the system service before running the reader:

```bash
sudo killall -9 com.apple.ifdreader
```

### Card Detection Issues

If the reader is detected but the card is not read:
1. Unplug the reader and plug it back in.
2. Ensure the card is inserted fully with the chip facing up.
3. Check the console logs for specific error messages.

## Testing

A simple test page is included. Open `test.html` in your browser to verify functionality without writing any code.

## License

MIT License
