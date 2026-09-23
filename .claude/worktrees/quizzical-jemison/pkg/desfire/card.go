package desfire

import (
	"encoding/binary"
	"fmt"
	"time"
)

// CardMetadata represents File 0: Card Metadata (read-only after issuance).
// Total: 18 bytes
type CardMetadata struct {
	UID          [7]byte // Factory-set card UID
	CardType     byte    // 0x01=General, 0x02=Student, 0x03=Senior
	IssueDate    uint32  // Unix timestamp
	ExpiryDate   uint32  // Unix timestamp
	IssuerRegion uint16  // Region code (e.g., province)
}

// Marshal serializes CardMetadata to 18 bytes for writing to File 0.
func (m *CardMetadata) Marshal() []byte {
	b := make([]byte, 18)
	copy(b[0:7], m.UID[:])
	b[7] = m.CardType
	binary.LittleEndian.PutUint32(b[8:12], m.IssueDate)
	binary.LittleEndian.PutUint32(b[12:16], m.ExpiryDate)
	binary.LittleEndian.PutUint16(b[16:18], m.IssuerRegion)
	return b
}

// UnmarshalCardMetadata deserializes 18 bytes into CardMetadata.
func UnmarshalCardMetadata(b []byte) (*CardMetadata, error) {
	if len(b) < 18 {
		return nil, fmt.Errorf("card metadata requires 18 bytes, got %d", len(b))
	}
	m := &CardMetadata{
		CardType:     b[7],
		IssueDate:    binary.LittleEndian.Uint32(b[8:12]),
		ExpiryDate:   binary.LittleEndian.Uint32(b[12:16]),
		IssuerRegion: binary.LittleEndian.Uint16(b[16:18]),
	}
	copy(m.UID[:], b[0:7])
	return m, nil
}

// IsExpired checks if the card has passed its expiry date.
func (m *CardMetadata) IsExpired() bool {
	return time.Now().Unix() > int64(m.ExpiryDate)
}

// CardTypeName returns the human-readable name for the card type.
func (m *CardMetadata) CardTypeName() string {
	switch m.CardType {
	case CardTypeGeneral:
		return "general"
	case CardTypeStudent:
		return "student"
	case CardTypeSenior:
		return "senior"
	default:
		return fmt.Sprintf("unknown(0x%02X)", m.CardType)
	}
}

// TransactionRecord represents a single entry in File 2: Cyclic Transaction Log.
// Total: 29 bytes + 3 bytes padding = 32 bytes per record
type TransactionRecord struct {
	TxnID          uint32 // Sequential transaction ID
	Timestamp      uint32 // Unix timestamp
	Amount         int32  // Signed: negative=debit, positive=credit
	TerminalID     uint32 // Terminal that processed the transaction
	RunningBalance int32  // Balance after this transaction
	TxnType        byte   // 0x01=purchase, 0x02=topup, 0x03=refund
	MAC            [8]byte // AES-CMAC over the above fields
}

const TransactionRecordSize = 32

// Transaction types
const (
	TxnTypePurchase byte = 0x01
	TxnTypeTopUp    byte = 0x02
	TxnTypeRefund   byte = 0x03
)

// Marshal serializes a TransactionRecord to 32 bytes for the cyclic log.
func (t *TransactionRecord) Marshal() []byte {
	b := make([]byte, TransactionRecordSize)
	binary.LittleEndian.PutUint32(b[0:4], t.TxnID)
	binary.LittleEndian.PutUint32(b[4:8], t.Timestamp)
	putInt32LE(b[8:12], t.Amount)
	binary.LittleEndian.PutUint32(b[12:16], t.TerminalID)
	putInt32LE(b[16:20], t.RunningBalance)
	b[20] = t.TxnType
	copy(b[21:29], t.MAC[:])
	// bytes 29-31 are padding (zeroed)
	return b
}

// MACInput returns the bytes that should be MACed (all fields except the MAC itself).
func (t *TransactionRecord) MACInput() []byte {
	b := make([]byte, 21)
	binary.LittleEndian.PutUint32(b[0:4], t.TxnID)
	binary.LittleEndian.PutUint32(b[4:8], t.Timestamp)
	putInt32LE(b[8:12], t.Amount)
	binary.LittleEndian.PutUint32(b[12:16], t.TerminalID)
	putInt32LE(b[16:20], t.RunningBalance)
	b[20] = t.TxnType
	return b
}

// UnmarshalTransactionRecord deserializes 32 bytes into a TransactionRecord.
func UnmarshalTransactionRecord(b []byte) (*TransactionRecord, error) {
	if len(b) < TransactionRecordSize {
		return nil, fmt.Errorf("transaction record requires %d bytes, got %d", TransactionRecordSize, len(b))
	}
	t := &TransactionRecord{
		TxnID:          binary.LittleEndian.Uint32(b[0:4]),
		Timestamp:      binary.LittleEndian.Uint32(b[4:8]),
		Amount:         getInt32LE(b[8:12]),
		TerminalID:     binary.LittleEndian.Uint32(b[12:16]),
		RunningBalance: getInt32LE(b[16:20]),
		TxnType:        b[20],
	}
	copy(t.MAC[:], b[21:29])
	return t, nil
}

// putInt32LE writes a signed int32 in little-endian.
func putInt32LE(b []byte, v int32) {
	binary.LittleEndian.PutUint32(b, uint32(v))
}

// getInt32LE reads a signed int32 from little-endian bytes.
func getInt32LE(b []byte) int32 {
	return int32(binary.LittleEndian.Uint32(b))
}
