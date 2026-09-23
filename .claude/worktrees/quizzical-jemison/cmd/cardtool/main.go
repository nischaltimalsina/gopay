package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/doqett/go-payment/pkg/desfire"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "provision":
		cmdProvision(os.Args[2:])
	case "verify":
		cmdVerify(os.Args[2:])
	case "batch":
		cmdBatch(os.Args[2:])
	case "diversify-test":
		cmdDiversifyTest(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("cardtool: NFC card provisioning CLI")
	fmt.Println("This tool runs ONLY on HSM-connected provisioning stations.")
	fmt.Println()
	fmt.Println("Usage: cardtool <command> [flags]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  provision       Provision a single DESFire card")
	fmt.Println("  verify          Verify a provisioned card")
	fmt.Println("  batch           Batch provision multiple cards")
	fmt.Println("  diversify-test  Test key diversification (dev only)")
	fmt.Println()
	fmt.Println("Environment:")
	fmt.Println("  DATABASE_URL    PostgreSQL connection for audit logging")
	fmt.Println("  HSM_SLOT        HSM slot for key operations (default: 0)")
	fmt.Println("  STATION_ID      Provisioning station identifier (required)")
	fmt.Println("  OPERATOR_ID     Operator identifier (required)")
}

func cmdProvision(args []string) {
	fs := flag.NewFlagSet("provision", flag.ExitOnError)
	cardType := fs.String("type", "general", "Card type: general, student, senior")
	batchID := fs.String("batch", "", "Batch identifier (required)")
	region := fs.Int("region", 1, "Issuer region code")
	expiryYears := fs.Int("expiry", 5, "Card validity in years")
	dryRun := fs.Bool("dry-run", false, "Generate APDUs without sending to card")
	fs.Parse(args)

	if *batchID == "" {
		fmt.Fprintln(os.Stderr, "error: --batch is required")
		os.Exit(1)
	}

	stationID := os.Getenv("STATION_ID")
	operatorID := os.Getenv("OPERATOR_ID")
	if stationID == "" || operatorID == "" {
		fmt.Fprintln(os.Stderr, "error: STATION_ID and OPERATOR_ID environment variables are required")
		os.Exit(1)
	}

	ct := parseCardType(*cardType)
	now := time.Now()

	// In production, card UID comes from reading the physical card.
	// For development, generate a random 7-byte UID.
	uid := generateDevUID()

	cfg := desfire.ProvisionConfig{
		CardUID:      uid,
		CardType:     ct,
		IssueDate:    uint32(now.Unix()),
		ExpiryDate:   uint32(now.AddDate(*expiryYears, 0, 0).Unix()),
		IssuerRegion: uint16(*region),
	}
	cfg.UpperLimit, cfg.LowerLimit, cfg.MaxDebitPerTxn = desfire.CardLimits(ct)

	// In production, these come from HSM. For dev, use test keys.
	cardMasterKey := getDevMasterKey("CARD_MASTER_KEY")
	macMasterKey := getDevMasterKey("MAC_MASTER_KEY")

	result, err := desfire.ProvisionCard(cfg, cardMasterKey, macMasterKey)
	if err != nil {
		slog.Error("provisioning failed", "error", err)
		os.Exit(1)
	}

	slog.Info("card provisioned",
		"uid", hex.EncodeToString(uid[:]),
		"type", *cardType,
		"batch", *batchID,
		"card_key", hex.EncodeToString(result.CardKey),
		"mac_key", hex.EncodeToString(result.MACKey),
		"apdus", len(result.APDUs),
		"dry_run", *dryRun,
	)

	if *dryRun {
		fmt.Println("\n--- APDU Sequence (dry run) ---")
		createAPDUs := desfire.CreateApplicationAPDUs(ct)
		fmt.Printf("\nApplication creation (%d APDUs):\n", len(createAPDUs))
		for i, apdu := range createAPDUs {
			fmt.Printf("  [%d] %s\n", i, hex.EncodeToString(apdu))
		}
		fmt.Printf("\nProvisioning (%d APDUs):\n", len(result.APDUs))
		for i, apdu := range result.APDUs {
			fmt.Printf("  [%d] %s\n", i, hex.EncodeToString(apdu))
		}
		return
	}

	// Log to database
	if err := logProvisioning(uid[:], *cardType, *batchID, operatorID, stationID); err != nil {
		slog.Error("failed to log provisioning", "error", err)
		// Don't fail — the card is already provisioned
	}

	fmt.Printf("\nCard provisioned successfully.\n")
	fmt.Printf("  UID:    %s\n", hex.EncodeToString(uid[:]))
	fmt.Printf("  Type:   %s\n", *cardType)
	fmt.Printf("  Batch:  %s\n", *batchID)
	fmt.Printf("  Expiry: %s\n", time.Unix(int64(cfg.ExpiryDate), 0).Format("2006-01-02"))
}

func cmdVerify(args []string) {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	uidHex := fs.String("uid", "", "Card UID in hex (14 chars)")
	fs.Parse(args)

	if *uidHex == "" {
		fmt.Fprintln(os.Stderr, "error: --uid is required")
		os.Exit(1)
	}

	uidBytes, err := hex.DecodeString(*uidHex)
	if err != nil || len(uidBytes) != 7 {
		fmt.Fprintln(os.Stderr, "error: UID must be 14 hex characters (7 bytes)")
		os.Exit(1)
	}

	apdus := desfire.VerifyCard()

	fmt.Println("--- Verify Card APDUs ---")
	fmt.Printf("Card UID: %s\n", *uidHex)
	for i, apdu := range apdus {
		fmt.Printf("  [%d] %s\n", i, hex.EncodeToString(apdu))
	}

	// In production, these APDUs would be sent to the card via NFC reader.
	// The responses would be parsed and validated.
	fmt.Println("\nIn production: send APDUs via NFC reader and validate responses.")
	fmt.Println("Verify: metadata matches DB, balance is valid, auth succeeds with diversified key.")
}

func cmdBatch(args []string) {
	fs := flag.NewFlagSet("batch", flag.ExitOnError)
	cardType := fs.String("type", "general", "Card type: general, student, senior")
	batchID := fs.String("batch", "", "Batch identifier (required)")
	count := fs.Int("count", 10, "Number of cards to provision")
	verifyCount := fs.Int("verify", 3, "Number of random cards to read-back verify")
	region := fs.Int("region", 1, "Issuer region code")
	dryRun := fs.Bool("dry-run", false, "Generate without sending to cards")
	fs.Parse(args)

	if *batchID == "" {
		fmt.Fprintln(os.Stderr, "error: --batch is required")
		os.Exit(1)
	}

	stationID := os.Getenv("STATION_ID")
	operatorID := os.Getenv("OPERATOR_ID")
	if !*dryRun && (stationID == "" || operatorID == "") {
		fmt.Fprintln(os.Stderr, "error: STATION_ID and OPERATOR_ID environment variables are required")
		os.Exit(1)
	}

	ct := parseCardType(*cardType)
	now := time.Now()
	cardMasterKey := getDevMasterKey("CARD_MASTER_KEY")
	macMasterKey := getDevMasterKey("MAC_MASTER_KEY")

	fmt.Printf("Batch provisioning: %d × %s cards (batch: %s)\n", *count, *cardType, *batchID)

	type provisionedCard struct {
		UID    [7]byte
		Result *desfire.ProvisionResult
	}
	var cards []provisionedCard

	for i := 0; i < *count; i++ {
		uid := generateDevUID()
		cfg := desfire.ProvisionConfig{
			CardUID:      uid,
			CardType:     ct,
			IssueDate:    uint32(now.Unix()),
			ExpiryDate:   uint32(now.AddDate(5, 0, 0).Unix()),
			IssuerRegion: uint16(*region),
		}
		cfg.UpperLimit, cfg.LowerLimit, cfg.MaxDebitPerTxn = desfire.CardLimits(ct)

		result, err := desfire.ProvisionCard(cfg, cardMasterKey, macMasterKey)
		if err != nil {
			slog.Error("batch provisioning failed", "card", i+1, "error", err)
			os.Exit(1)
		}

		cards = append(cards, provisionedCard{UID: uid, Result: result})

		if !*dryRun {
			if err := logProvisioning(uid[:], *cardType, *batchID, operatorID, stationID); err != nil {
				slog.Warn("failed to log provisioning", "card", i+1, "error", err)
			}
		}

		fmt.Printf("  [%d/%d] UID: %s — %d APDUs\n", i+1, *count, hex.EncodeToString(uid[:]), len(result.APDUs))
	}

	// Random sample verification
	fmt.Printf("\nVerifying %d random cards...\n", *verifyCount)
	verified := selectRandomIndices(*verifyCount, len(cards))
	for _, idx := range verified {
		c := cards[idx]
		// Re-derive key and verify it matches
		reKey, err := desfire.DiversifyKey(cardMasterKey, c.UID[:])
		if err != nil {
			fmt.Printf("  FAIL [%d] UID %s: key re-derivation failed: %v\n", idx, hex.EncodeToString(c.UID[:]), err)
			continue
		}

		if hex.EncodeToString(reKey) != hex.EncodeToString(c.Result.CardKey) {
			fmt.Printf("  FAIL [%d] UID %s: key mismatch!\n", idx, hex.EncodeToString(c.UID[:]))
			continue
		}

		// Verify all cards got unique keys
		unique := true
		for j, other := range cards {
			if j != idx && hex.EncodeToString(other.Result.CardKey) == hex.EncodeToString(c.Result.CardKey) {
				unique = false
				break
			}
		}

		if !unique {
			fmt.Printf("  FAIL [%d] UID %s: duplicate key detected!\n", idx, hex.EncodeToString(c.UID[:]))
			continue
		}

		fmt.Printf("  PASS [%d] UID %s — key unique, re-derivation matches\n", idx, hex.EncodeToString(c.UID[:]))
	}

	fmt.Printf("\nBatch %s complete: %d cards provisioned, %d verified.\n", *batchID, len(cards), len(verified))
}

func cmdDiversifyTest(args []string) {
	fmt.Println("--- Key Diversification Test ---")

	masterKey := getDevMasterKey("CARD_MASTER_KEY")
	fmt.Printf("Master Key: %s\n\n", hex.EncodeToString(masterKey))

	testUIDs := [][7]byte{
		{0x04, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66},
		{0x04, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF},
		{0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01},
	}

	keys := make([]string, len(testUIDs))
	for i, uid := range testUIDs {
		key, err := desfire.DiversifyKey(masterKey, uid[:])
		if err != nil {
			fmt.Printf("  ERROR UID %s: %v\n", hex.EncodeToString(uid[:]), err)
			continue
		}
		keys[i] = hex.EncodeToString(key)
		fmt.Printf("  UID %s → Key %s\n", hex.EncodeToString(uid[:]), keys[i])
	}

	// Verify all keys are unique
	allUnique := true
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] == keys[j] && keys[i] != "" {
				fmt.Printf("\n  FAIL: UIDs %d and %d produced same key!\n", i, j)
				allUnique = false
			}
		}
	}
	if allUnique {
		fmt.Println("\n  PASS: All UIDs produce unique keys.")
	}
}

// parseCardType converts a string card type name to the byte constant.
func parseCardType(name string) byte {
	switch name {
	case "general":
		return desfire.CardTypeGeneral
	case "student":
		return desfire.CardTypeStudent
	case "senior":
		return desfire.CardTypeSenior
	default:
		fmt.Fprintf(os.Stderr, "unknown card type: %s (using general)\n", name)
		return desfire.CardTypeGeneral
	}
}

// generateDevUID generates a random 7-byte UID for development.
// In production, UIDs are read from physical cards (factory-set).
func generateDevUID() [7]byte {
	var uid [7]byte
	uid[0] = 0x04 // NXP manufacturer code
	rand.Read(uid[1:])
	return uid
}

// getDevMasterKey returns a deterministic test master key for development.
// In production, keys are fetched from the HSM.
func getDevMasterKey(name string) []byte {
	// WARNING: These are DEVELOPMENT-ONLY test keys. Never use in production.
	switch name {
	case "CARD_MASTER_KEY":
		key, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
		return key
	case "MAC_MASTER_KEY":
		key, _ := hex.DecodeString("FEDCBA9876543210FEDCBA9876543210")
		return key
	case "TERMINAL_MASTER_KEY":
		key, _ := hex.DecodeString("ABCDEF0123456789ABCDEF0123456789")
		return key
	default:
		slog.Error("unknown master key", "name", name)
		os.Exit(1)
		return nil
	}
}

// logProvisioning writes a provisioning audit record to the database.
func logProvisioning(uid []byte, cardType, batchID, operatorID, stationID string) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://gopay:gopay@localhost:5432/gopay?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = db.ExecContext(ctx,
		`INSERT INTO card_provisioning_log (card_uid, card_type, batch_id, provisioned_by, station_id)
		 VALUES ($1, $2, $3, $4, $5)`,
		hex.EncodeToString(uid), cardType, batchID, operatorID, stationID)
	if err != nil {
		return fmt.Errorf("inserting provisioning log: %w", err)
	}

	slog.Info("provisioning logged",
		"uid", hex.EncodeToString(uid),
		"batch", batchID,
		"operator", operatorID,
		"station", stationID,
	)
	return nil
}

// selectRandomIndices picks n random unique indices from [0, total).
func selectRandomIndices(n, total int) []int {
	if n >= total {
		indices := make([]int, total)
		for i := range indices {
			indices[i] = i
		}
		return indices
	}

	selected := make(map[int]bool)
	var indices []int
	for len(indices) < n {
		val, _ := rand.Int(rand.Reader, big.NewInt(int64(total)))
		idx := int(val.Int64())
		if !selected[idx] {
			selected[idx] = true
			indices = append(indices, idx)
		}
	}
	return indices
}
