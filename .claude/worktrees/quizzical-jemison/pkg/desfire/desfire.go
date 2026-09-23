// Package desfire implements the MIFARE DESFire EV2/EV3 protocol for NFC card communication.
// This library handles APDU construction, mutual authentication, and value file operations.
package desfire

// DESFire command bytes
const (
	CmdSelectApplication  byte = 0x5A
	CmdAuthenticateAES    byte = 0xAA
	CmdGetValue           byte = 0x6C
	CmdDebit              byte = 0xDC
	CmdCredit             byte = 0x0C
	CmdCommitTransaction  byte = 0xC7
	CmdAbortTransaction   byte = 0xA7
	CmdReadData           byte = 0xBD
	CmdWriteData          byte = 0x3D
	CmdReadRecords        byte = 0xBB
	CmdGetFileSettings    byte = 0xF5
	CmdCreateApplication  byte = 0xCA
	CmdCreateValueFile    byte = 0xCC
	CmdCreateStdDataFile  byte = 0xCD
	CmdCreateCyclicRecordFile byte = 0xC0
	CmdGetVersion         byte = 0x60
	CmdGetCardUID         byte = 0x51
	CmdAdditionalFrame    byte = 0xAF
	CmdChangeKey          byte = 0xC4
)

// Status codes
const (
	StatusOK             byte = 0x00
	StatusAdditionalFrame byte = 0xAF
	StatusAuthError      byte = 0xAE
	StatusPermissionDenied byte = 0x9D
	StatusBoundaryError  byte = 0xBE // Value file limit exceeded
	StatusIntegrityError byte = 0x1E
)

// Application ID for Go Payment
var AppID = [3]byte{0x47, 0x50, 0x59} // "GPY"

// File IDs within the application
const (
	FileMetadata       byte = 0x00 // Card metadata (read-only after issuance)
	FileBalance        byte = 0x01 // Balance value file
	FileTransactionLog byte = 0x02 // Cyclic transaction log (last 10 txns)
	FileBlacklistVer   byte = 0x03 // Blacklist version
)

// Card type identifiers
const (
	CardTypeGeneral byte = 0x01
	CardTypeStudent byte = 0x02
	CardTypeSenior  byte = 0x03
)

// APDU represents an ISO 7816-4 APDU command for DESFire (wrapped mode).
type APDU struct {
	Command byte
	Data    []byte
}

// Response represents a DESFire response.
type Response struct {
	Status byte
	Data   []byte
}

// IsSuccess returns true if the response indicates success.
func (r *Response) IsSuccess() bool {
	return r.Status == StatusOK
}

// IsAdditionalFrame returns true if more data is available.
func (r *Response) IsAdditionalFrame() bool {
	return r.Status == StatusAdditionalFrame
}

// BuildAPDU constructs a DESFire Native command wrapped in ISO 7816-4 APDU.
// DESFire wrapping: CLA=0x90, INS=cmd, P1=0x00, P2=0x00, Lc=len(data), Data, Le=0x00
func BuildAPDU(cmd byte, data []byte) []byte {
	apdu := make([]byte, 0, 6+len(data))
	apdu = append(apdu, 0x90) // CLA
	apdu = append(apdu, cmd)  // INS
	apdu = append(apdu, 0x00) // P1
	apdu = append(apdu, 0x00) // P2
	if len(data) > 0 {
		apdu = append(apdu, byte(len(data))) // Lc
		apdu = append(apdu, data...)
	}
	apdu = append(apdu, 0x00) // Le
	return apdu
}

// ParseResponse extracts status and data from a DESFire Native response.
// Response format: [data...] [SW1] [SW2] where SW1=0x91 and SW2=status
func ParseResponse(raw []byte) *Response {
	if len(raw) < 2 {
		return &Response{Status: 0xFF}
	}
	return &Response{
		Status: raw[len(raw)-1], // SW2 is the DESFire status
		Data:   raw[:len(raw)-2],
	}
}

// SelectApplication builds a Select Application APDU.
func SelectApplication(appID [3]byte) []byte {
	return BuildAPDU(CmdSelectApplication, appID[:])
}

// AuthenticateAES builds the first step of AES mutual authentication.
// keyNo is the key number within the application (0-13).
func AuthenticateAES(keyNo byte) []byte {
	return BuildAPDU(CmdAuthenticateAES, []byte{keyNo})
}

// GetValue builds a Get Value APDU for a value file.
func GetValue(fileNo byte) []byte {
	return BuildAPDU(CmdGetValue, []byte{fileNo})
}

// Debit builds a Debit APDU for a value file.
// Amount is in the file's native unit (paisa for our system).
func Debit(fileNo byte, amount int32) []byte {
	data := make([]byte, 5)
	data[0] = fileNo
	data[1] = byte(amount)
	data[2] = byte(amount >> 8)
	data[3] = byte(amount >> 16)
	data[4] = byte(amount >> 24)
	return BuildAPDU(CmdDebit, data)
}

// Credit builds a Credit APDU for a value file.
func Credit(fileNo byte, amount int32) []byte {
	data := make([]byte, 5)
	data[0] = fileNo
	data[1] = byte(amount)
	data[2] = byte(amount >> 8)
	data[3] = byte(amount >> 16)
	data[4] = byte(amount >> 24)
	return BuildAPDU(CmdCredit, data)
}

// CommitTransaction builds a Commit Transaction APDU.
func CommitTransaction() []byte {
	return BuildAPDU(CmdCommitTransaction, nil)
}

// AbortTransaction builds an Abort Transaction APDU.
func AbortTransaction() []byte {
	return BuildAPDU(CmdAbortTransaction, nil)
}

// ReadData builds a Read Data APDU for a standard data file.
func ReadData(fileNo byte, offset, length int) []byte {
	data := make([]byte, 7)
	data[0] = fileNo
	data[1] = byte(offset)
	data[2] = byte(offset >> 8)
	data[3] = byte(offset >> 16)
	data[4] = byte(length)
	data[5] = byte(length >> 8)
	data[6] = byte(length >> 16)
	return BuildAPDU(CmdReadData, data)
}

// WriteData builds a Write Data APDU for a standard data file.
func WriteData(fileNo byte, offset int, payload []byte) []byte {
	data := make([]byte, 7+len(payload))
	data[0] = fileNo
	data[1] = byte(offset)
	data[2] = byte(offset >> 8)
	data[3] = byte(offset >> 16)
	data[4] = byte(len(payload))
	data[5] = byte(len(payload) >> 8)
	data[6] = byte(len(payload) >> 16)
	copy(data[7:], payload)
	return BuildAPDU(CmdWriteData, data)
}

// ReadRecords builds a Read Records APDU for a cyclic/linear record file.
func ReadRecords(fileNo byte, recordOffset, recordCount int) []byte {
	data := make([]byte, 7)
	data[0] = fileNo
	data[1] = byte(recordOffset)
	data[2] = byte(recordOffset >> 8)
	data[3] = byte(recordOffset >> 16)
	data[4] = byte(recordCount)
	data[5] = byte(recordCount >> 8)
	data[6] = byte(recordCount >> 16)
	return BuildAPDU(CmdReadRecords, data)
}

// GetVersion builds a Get Version APDU.
func GetVersion() []byte {
	return BuildAPDU(CmdGetVersion, nil)
}

// ParseValue parses a 4-byte little-endian value from a GetValue response.
func ParseValue(data []byte) int32 {
	if len(data) < 4 {
		return 0
	}
	return int32(data[0]) | int32(data[1])<<8 | int32(data[2])<<16 | int32(data[3])<<24
}
