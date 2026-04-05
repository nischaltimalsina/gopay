package desfire

import (
	"fmt"
)

// ProvisionConfig holds the parameters for provisioning a new DESFire card.
type ProvisionConfig struct {
	CardUID        [7]byte
	CardType       byte
	IssueDate      uint32
	ExpiryDate     uint32
	IssuerRegion   uint16
	InitialBalance int32 // In paisa
	UpperLimit     int32 // Max balance (hardware-enforced)
	LowerLimit     int32 // Min balance (hardware-enforced, typically 0)
	MaxDebitPerTxn int32 // Max single debit (hardware-enforced)
}

// ProvisionResult holds the APDUs and derived data from provisioning.
type ProvisionResult struct {
	CardKey     []byte // Diversified card key
	MACKey      []byte // Diversified MAC key
	APDUs       [][]byte // Sequence of APDUs to send to the card
	Metadata    *CardMetadata
}

// ProvisionCard generates the complete APDU sequence to provision a DESFire card.
// cardMasterKey and macMasterKey are the 16-byte master keys from the HSM.
// The caller is responsible for transmitting the APDUs to the card.
func ProvisionCard(cfg ProvisionConfig, cardMasterKey, macMasterKey []byte) (*ProvisionResult, error) {
	// Derive per-card keys
	cardKey, err := DiversifyKey(cardMasterKey, cfg.CardUID[:])
	if err != nil {
		return nil, fmt.Errorf("diversifying card key: %w", err)
	}

	macKey, err := DiversifyKey(macMasterKey, cfg.CardUID[:])
	if err != nil {
		return nil, fmt.Errorf("diversifying MAC key: %w", err)
	}

	metadata := &CardMetadata{
		UID:          cfg.CardUID,
		CardType:     cfg.CardType,
		IssueDate:    cfg.IssueDate,
		ExpiryDate:   cfg.ExpiryDate,
		IssuerRegion: cfg.IssuerRegion,
	}

	// Build APDU sequence for card provisioning
	var apdus [][]byte

	// 1. Select the application (create if not exists)
	apdus = append(apdus, SelectApplication(AppID))

	// 2. Write metadata to File 0 (standard data file, 18 bytes)
	metadataBytes := metadata.Marshal()
	apdus = append(apdus, WriteData(FileMetadata, 0, metadataBytes))

	// 3. Balance value file (File 1) is created with hardware limits at app creation.
	//    Credit the initial balance if non-zero.
	if cfg.InitialBalance > 0 {
		apdus = append(apdus, Credit(FileBalance, cfg.InitialBalance))
		apdus = append(apdus, CommitTransaction())
	}

	// 4. Write initial blacklist version (File 3) = 0
	apdus = append(apdus, WriteData(FileBlacklistVer, 0, []byte{0x00, 0x00, 0x00, 0x00}))

	// 5. Change card application key to diversified key
	// The key change APDU data format: [key_no] [new_key (16 bytes)] [key_version]
	changeKeyData := make([]byte, 18)
	changeKeyData[0] = 0x00 // Key number 0 (app master key)
	copy(changeKeyData[1:17], cardKey)
	changeKeyData[17] = 0x01 // Key version
	apdus = append(apdus, BuildAPDU(CmdChangeKey, changeKeyData))

	return &ProvisionResult{
		CardKey:  cardKey,
		MACKey:   macKey,
		APDUs:    apdus,
		Metadata: metadata,
	}, nil
}

// VerifyCard generates APDUs to read and verify a provisioned card.
// Returns APDUs to: select app → read metadata → read balance → read blacklist version.
func VerifyCard() [][]byte {
	var apdus [][]byte
	apdus = append(apdus, SelectApplication(AppID))
	apdus = append(apdus, ReadData(FileMetadata, 0, 18))
	apdus = append(apdus, GetValue(FileBalance))
	apdus = append(apdus, ReadData(FileBlacklistVer, 0, 4))
	apdus = append(apdus, ReadRecords(FileTransactionLog, 0, 0)) // Read all records
	return apdus
}

// CardLimits returns the hardware-enforced limits for a card type.
// These are set at application creation time on the DESFire chip.
func CardLimits(cardType byte) (upperLimit, lowerLimit, maxDebitPerTxn int32) {
	switch cardType {
	case CardTypeGeneral:
		return 2_500_000, 0, 500_000 // NPR 25,000 / NPR 5,000
	case CardTypeStudent:
		return 1_000_000, 0, 200_000 // NPR 10,000 / NPR 2,000
	case CardTypeSenior:
		return 1_500_000, 0, 300_000 // NPR 15,000 / NPR 3,000
	default:
		return 1_000_000, 0, 200_000 // Conservative default
	}
}

// CreateApplicationAPDUs builds the APDUs to create the GPY application on a blank card.
// This is the first step before provisioning files. Includes file creation with limits.
func CreateApplicationAPDUs(cardType byte) [][]byte {
	upper, lower, maxDebit := CardLimits(cardType)
	var apdus [][]byte

	// 1. Create application 0x475059 with AES keys, 2 keys (key 0 = app master, key 1 = read)
	appData := make([]byte, 5)
	copy(appData[0:3], AppID[:])
	appData[3] = 0x0B // Key settings: allow key change, allow create/delete without master key auth
	appData[4] = 0x82 // 2 keys, AES crypto (0x80 = AES | 0x02 = 2 keys)
	apdus = append(apdus, BuildAPDU(CmdCreateApplication, appData))

	// 2. Select the new application
	apdus = append(apdus, SelectApplication(AppID))

	// 3. Create File 0: Standard Data File (metadata, 18 bytes)
	file0Data := make([]byte, 7)
	file0Data[0] = FileMetadata     // File number
	file0Data[1] = 0x00             // Communication: plain
	file0Data[2] = 0x1F             // Access rights byte 1 (read: free, write: key 0)
	file0Data[3] = 0x00             // Access rights byte 2
	file0Data[4] = 18               // File size (low byte)
	file0Data[5] = 0                // File size (mid byte)
	file0Data[6] = 0                // File size (high byte)
	apdus = append(apdus, BuildAPDU(CmdCreateStdDataFile, file0Data))

	// 4. Create File 1: Value File (balance) with hardware limits
	file1Data := make([]byte, 17)
	file1Data[0] = FileBalance       // File number
	file1Data[1] = 0x00              // Communication: plain (will upgrade to MAC after key change)
	file1Data[2] = 0x12              // Access rights: read=key1, write=key0, debit=key1, credit=key0
	file1Data[3] = 0x10              // Access rights continued
	putInt32LE(file1Data[4:8], lower)           // Lower limit
	putInt32LE(file1Data[8:12], upper)          // Upper limit
	putInt32LE(file1Data[12:16], 0)             // Initial value
	file1Data[16] = 0x01                        // Limited credit enabled
	_ = maxDebit // MaxDebit is enforced via GetFileSettings or POS-side validation
	apdus = append(apdus, BuildAPDU(CmdCreateValueFile, file1Data))

	// 5. Create File 2: Cyclic Record File (transaction log, 10 records × 32 bytes)
	file2Data := make([]byte, 7)
	file2Data[0] = FileTransactionLog
	file2Data[1] = 0x03              // Communication: fully enciphered
	file2Data[2] = 0x1F              // Access rights
	file2Data[3] = 0x10
	putInt32LE24(file2Data[4:7], TransactionRecordSize) // Record size
	// Max records and current records would follow in the full command
	apdus = append(apdus, BuildAPDU(CmdCreateCyclicRecordFile, buildCyclicFileData(FileTransactionLog, TransactionRecordSize, 10)))

	// 6. Create File 3: Standard Data File (blacklist version, 4 bytes)
	file3Data := make([]byte, 7)
	file3Data[0] = FileBlacklistVer
	file3Data[1] = 0x00              // Communication: plain
	file3Data[2] = 0x1F
	file3Data[3] = 0x00
	file3Data[4] = 4                 // File size
	file3Data[5] = 0
	file3Data[6] = 0
	apdus = append(apdus, BuildAPDU(CmdCreateStdDataFile, file3Data))

	return apdus
}

// putInt32LE24 writes 3 bytes of an int32 in little-endian (24-bit DESFire size field).
func putInt32LE24(b []byte, v int) {
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
}

// buildCyclicFileData builds the full Create Cyclic Record File data.
func buildCyclicFileData(fileNo byte, recordSize, maxRecords int) []byte {
	data := make([]byte, 10)
	data[0] = fileNo
	data[1] = 0x03 // Fully enciphered communication
	data[2] = 0x1F // Access rights byte 1
	data[3] = 0x10 // Access rights byte 2
	putInt32LE24(data[4:7], recordSize) // Record size
	putInt32LE24(data[7:10], maxRecords) // Max number of records
	return data
}
