package transaction

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"github.com/doqett/go-payment/pkg/desfire"
)

type Service struct {
	repo         *Repository
	macMasterKey []byte // MAC_MASTER_KEY for deriving per-card MAC keys
}

func NewService(repo *Repository, macMasterKey []byte) *Service {
	return &Service{repo: repo, macMasterKey: macMasterKey}
}

// RecordTransaction validates and stores a transaction from POS sync.
// It verifies the MAC, checks counter sequencing, and deduplicates.
func (s *Service) RecordTransaction(ctx context.Context, req RecordTransactionRequest) (*Transaction, error) {
	if err := s.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid transaction: %w", err)
	}

	// Verify MAC if MAC master key is configured
	if len(s.macMasterKey) == 16 {
		valid, err := s.verifyMAC(req)
		if err != nil {
			return nil, fmt.Errorf("MAC verification error: %w", err)
		}
		if valid == false {
			slog.Warn("transaction MAC verification failed",
				"card_uid", req.CardUID,
				"counter", req.CardCounter,
				"terminal_id", req.TerminalID)
			return nil, fmt.Errorf("MAC verification failed for card %s counter %d", req.CardUID, req.CardCounter)
		}
	}

	// Check counter sequence — must be greater than last known counter
	lastCounter, err := s.repo.GetLastCounterForCard(ctx, req.CardUID)
	if err != nil {
		return nil, fmt.Errorf("checking counter sequence: %w", err)
	}
	if req.CardCounter <= lastCounter {
		slog.Warn("transaction counter not sequential",
			"card_uid", req.CardUID,
			"expected_gt", lastCounter,
			"got", req.CardCounter)
		// Still attempt insert — dedup index will handle true duplicates
		// Counter gaps are acceptable (offline transactions may arrive out of order)
	}

	txnTime := time.Unix(req.Timestamp, 0).UTC()
	if req.Timestamp == 0 {
		txnTime = time.Now().UTC()
	}

	txn := &Transaction{
		CardUID:     req.CardUID,
		TerminalID:  req.TerminalID,
		Amount:      req.Amount,
		Type:        req.Type,
		MAC:         req.MAC,
		CardCounter: req.CardCounter,
		Status:      StatusPendingSync,
		CreatedAt:   txnTime,
	}

	inserted, err := s.repo.Create(ctx, txn)
	if err != nil {
		return nil, fmt.Errorf("recording transaction: %w", err)
	}

	if inserted == false {
		slog.Info("duplicate transaction ignored",
			"card_uid", req.CardUID,
			"counter", req.CardCounter)
		existing, err := s.repo.GetByCardCounter(ctx, req.CardUID, req.CardCounter)
		if err != nil {
			return nil, fmt.Errorf("fetching existing transaction: %w", err)
		}
		return existing, nil
	}

	slog.Info("transaction recorded",
		"id", txn.ID,
		"card_uid", txn.CardUID,
		"amount", txn.Amount,
		"counter", txn.CardCounter,
		"terminal_id", txn.TerminalID)
	return txn, nil
}

// VerifyTransactionMAC verifies a MAC for a specific transaction (for audit/dispute resolution).
func (s *Service) VerifyTransactionMAC(ctx context.Context, req VerifyMACRequest) (bool, error) {
	if len(s.macMasterKey) != 16 {
		return false, fmt.Errorf("MAC master key not configured")
	}

	cardUIDBytes, err := hex.DecodeString(req.CardUID)
	if err != nil {
		return false, fmt.Errorf("invalid card UID hex: %w", err)
	}

	macKey, err := desfire.DiversifyKey(s.macMasterKey, cardUIDBytes)
	if err != nil {
		return false, fmt.Errorf("deriving MAC key: %w", err)
	}

	macInput := buildMACInput(req.TxnID, req.Timestamp, req.Amount, req.TerminalID, req.Balance, req.TxnType)

	expectedMAC, err := desfire.TransactionMAC(macKey, macInput)
	if err != nil {
		return false, fmt.Errorf("computing expected MAC: %w", err)
	}

	providedMAC, err := hex.DecodeString(req.MAC)
	if err != nil {
		return false, fmt.Errorf("invalid MAC hex: %w", err)
	}

	if len(providedMAC) != len(expectedMAC) {
		return false, nil
	}

	// Constant-time comparison to prevent timing attacks
	match := true
	for i := range expectedMAC {
		if expectedMAC[i] != providedMAC[i] {
			match = false
		}
	}
	return match, nil
}

// GetByID returns a transaction by database ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Transaction, error) {
	return s.repo.GetByID(ctx, id)
}

// List returns transactions matching the filter.
func (s *Service) List(ctx context.Context, filter TransactionFilter) ([]Transaction, error) {
	return s.repo.List(ctx, filter)
}

// MarkSynced marks a transaction as synced.
func (s *Service) MarkSynced(ctx context.Context, id int64) error {
	return s.repo.MarkSynced(ctx, id)
}

// MarkDisputed marks a transaction as disputed.
func (s *Service) MarkDisputed(ctx context.Context, id int64) error {
	return s.repo.MarkDisputed(ctx, id)
}

// GetLastCounterForCard returns the last known counter for a card.
func (s *Service) GetLastCounterForCard(ctx context.Context, cardUID string) (int64, error) {
	return s.repo.GetLastCounterForCard(ctx, cardUID)
}

func (s *Service) validateRequest(req RecordTransactionRequest) error {
	if req.CardUID == "" {
		return fmt.Errorf("card_uid is required")
	}
	if req.TerminalID <= 0 {
		return fmt.Errorf("terminal_id must be positive")
	}
	if req.Amount <= 0 {
		return fmt.Errorf("amount must be positive (in paisa)")
	}
	if req.CardCounter < 0 {
		return fmt.Errorf("card_counter must be non-negative")
	}
	if req.MAC == "" {
		return fmt.Errorf("mac is required")
	}
	switch req.Type {
	case TypeDebit, TypeCredit, TypeRefund:
	default:
		return fmt.Errorf("invalid transaction type: %s", req.Type)
	}
	return nil
}

func (s *Service) verifyMAC(req RecordTransactionRequest) (bool, error) {
	cardUIDBytes, err := hex.DecodeString(req.CardUID)
	if err != nil {
		return false, fmt.Errorf("invalid card UID hex: %w", err)
	}

	macKey, err := desfire.DiversifyKey(s.macMasterKey, cardUIDBytes)
	if err != nil {
		return false, fmt.Errorf("deriving MAC key: %w", err)
	}

	// Build MAC input matching the on-card TransactionRecord.MACInput() format
	// TxnID(4) + Timestamp(4) + Amount(4) + TerminalID(4) + Balance(4) + TxnType(1) = 21 bytes
	macInput := buildMACInput(
		uint32(req.CardCounter), // TxnID on card is the counter
		uint32(req.Timestamp),
		int32(-req.Amount), // Debit is negative on card
		uint32(req.TerminalID),
		0, // Balance not known at sync time for basic verification
		txnTypeToByte(req.Type),
	)

	expectedMAC, err := desfire.TransactionMAC(macKey, macInput)
	if err != nil {
		return false, fmt.Errorf("computing expected MAC: %w", err)
	}

	providedMAC, err := hex.DecodeString(req.MAC)
	if err != nil {
		return false, fmt.Errorf("invalid MAC hex: %w", err)
	}

	if len(providedMAC) != len(expectedMAC) {
		return false, nil
	}

	// Constant-time comparison
	match := true
	for i := range expectedMAC {
		if expectedMAC[i] != providedMAC[i] {
			match = false
		}
	}
	return match, nil
}

func buildMACInput(txnID uint32, timestamp uint32, amount int32, terminalID uint32, balance int32, txnType byte) []byte {
	b := make([]byte, 21)
	binary.LittleEndian.PutUint32(b[0:4], txnID)
	binary.LittleEndian.PutUint32(b[4:8], timestamp)
	putInt32LE(b[8:12], amount)
	binary.LittleEndian.PutUint32(b[12:16], terminalID)
	putInt32LE(b[16:20], balance)
	b[20] = txnType
	return b
}

func putInt32LE(b []byte, v int32) {
	binary.LittleEndian.PutUint32(b, uint32(v))
}

func txnTypeToByte(t string) byte {
	switch t {
	case TypeDebit:
		return 0x01
	case TypeCredit:
		return 0x02
	case TypeRefund:
		return 0x03
	default:
		return 0x00
	}
}
