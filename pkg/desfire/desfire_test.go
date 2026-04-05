package desfire

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"testing"
	"time"
)

func TestBuildAPDU_NoData(t *testing.T) {
	apdu := BuildAPDU(CmdCommitTransaction, nil)
	expected := []byte{0x90, CmdCommitTransaction, 0x00, 0x00, 0x00}
	if !bytes.Equal(apdu, expected) {
		t.Errorf("got %s, want %s", hex.EncodeToString(apdu), hex.EncodeToString(expected))
	}
}

func TestBuildAPDU_WithData(t *testing.T) {
	data := []byte{0x47, 0x50, 0x59}
	apdu := BuildAPDU(CmdSelectApplication, data)
	expected := []byte{0x90, CmdSelectApplication, 0x00, 0x00, 0x03, 0x47, 0x50, 0x59, 0x00}
	if !bytes.Equal(apdu, expected) {
		t.Errorf("got %s, want %s", hex.EncodeToString(apdu), hex.EncodeToString(expected))
	}
}

func TestParseResponse_Success(t *testing.T) {
	raw := []byte{0xAA, 0xBB, 0x91, StatusOK}
	resp := ParseResponse(raw)
	if resp.Status != StatusOK {
		t.Errorf("status: got 0x%02X, want 0x%02X", resp.Status, StatusOK)
	}
	if !bytes.Equal(resp.Data, []byte{0xAA, 0xBB}) {
		t.Errorf("data mismatch")
	}
	if !resp.IsSuccess() {
		t.Error("expected IsSuccess")
	}
}

func TestParseResponse_AdditionalFrame(t *testing.T) {
	raw := []byte{0x01, 0x02, 0x03, 0x91, StatusAdditionalFrame}
	resp := ParseResponse(raw)
	if !resp.IsAdditionalFrame() {
		t.Error("expected IsAdditionalFrame")
	}
}

func TestParseResponse_TooShort(t *testing.T) {
	resp := ParseResponse([]byte{0x91})
	if resp.Status != 0xFF {
		t.Errorf("expected 0xFF, got 0x%02X", resp.Status)
	}
}

func TestSelectApplication(t *testing.T) {
	apdu := SelectApplication(AppID)
	if apdu[1] != CmdSelectApplication {
		t.Errorf("wrong cmd: 0x%02X", apdu[1])
	}
	if !bytes.Equal(apdu[5:8], AppID[:]) {
		t.Error("AppID not embedded")
	}
}

func TestDebitCredit_Encoding(t *testing.T) {
	amount := int32(50000)
	debitAPDU := Debit(FileBalance, amount)
	if debitAPDU[1] != CmdDebit {
		t.Errorf("debit cmd: 0x%02X", debitAPDU[1])
	}
	d := debitAPDU[5 : 5+5]
	got := int32(d[1]) | int32(d[2])<<8 | int32(d[3])<<16 | int32(d[4])<<24
	if got != amount {
		t.Errorf("amount: got %d, want %d", got, amount)
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want int32
	}{
		{"zero", []byte{0, 0, 0, 0}, 0},
		{"50000", []byte{0x50, 0xC3, 0x00, 0x00}, 50000},
		{"negative", []byte{0xB0, 0x3C, 0xFF, 0xFF}, -50000},
		{"short", []byte{0x01}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseValue(tt.data); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCommitAbortTransaction(t *testing.T) {
	if CommitTransaction()[1] != CmdCommitTransaction {
		t.Error("wrong commit")
	}
	if AbortTransaction()[1] != CmdAbortTransaction {
		t.Error("wrong abort")
	}
}

// RFC 4493 test vectors
func TestAESCMAC_RFC4493(t *testing.T) {
	key, _ := hex.DecodeString("2b7e151628aed2a6abf7158809cf4f3c")
	tests := []struct {
		name, msg, wantMAC string
	}{
		{"empty", "", "bb1d6929e95937287fa37d129b756746"},
		{"16B", "6bc1bee22e409f96e93d7e117393172a", "070a16b46b4d4144f79bdd9dd04a287c"},
		{"40B", "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e5130c81c46a35ce411", "dfa66747de9ae63030ca32611497c827"},
		{"64B", "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e5130c81c46a35ce411e5fbc1191a0a52eff69f2445df4f9b17ad2b417be66c3710", "51f0bebf7e3b9d92fc49741779363cfe"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, _ := hex.DecodeString(tt.msg)
			mac, err := AESCMAC(key, msg)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if hex.EncodeToString(mac) != tt.wantMAC {
				t.Errorf("got %s, want %s", hex.EncodeToString(mac), tt.wantMAC)
			}
		})
	}
}

func TestAESCMAC_InvalidKey(t *testing.T) {
	if _, err := AESCMAC([]byte{0x01, 0x02}, []byte{0x00}); err == nil {
		t.Error("expected error")
	}
}

func TestDiversifyKey_DifferentUIDs(t *testing.T) {
	master, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	uid1 := []byte{0x04, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66}
	uid2 := []byte{0x04, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	k1, _ := DiversifyKey(master, uid1)
	k2, _ := DiversifyKey(master, uid2)
	if bytes.Equal(k1, k2) {
		t.Error("different UIDs same key")
	}
	if len(k1) != 16 || len(k2) != 16 {
		t.Error("keys not 16 bytes")
	}
}

func TestDiversifyKey_Deterministic(t *testing.T) {
	master, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	uid := []byte{0x04, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66}
	k1, _ := DiversifyKey(master, uid)
	k2, _ := DiversifyKey(master, uid)
	if !bytes.Equal(k1, k2) {
		t.Error("not deterministic")
	}
}

func TestDiversifyKey_InvalidInputs(t *testing.T) {
	master, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	if _, err := DiversifyKey([]byte{0x01}, []byte{0x04}); err == nil {
		t.Error("expected error for short master")
	}
	if _, err := DiversifyKey(master, nil); err == nil {
		t.Error("expected error for nil UID")
	}
	if _, err := DiversifyKey(master, []byte{}); err == nil {
		t.Error("expected error for empty UID")
	}
}

func TestTransactionMAC(t *testing.T) {
	macKey, _ := hex.DecodeString("FEDCBA9876543210FEDCBA9876543210")
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}
	mac, err := TransactionMAC(macKey, data)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(mac) != 8 {
		t.Errorf("MAC length: %d, want 8", len(mac))
	}
	mac2, _ := TransactionMAC(macKey, data)
	if !bytes.Equal(mac, mac2) {
		t.Error("not deterministic")
	}
	mac3, _ := TransactionMAC(macKey, []byte{0xFF})
	if bytes.Equal(mac, mac3) {
		t.Error("different data same MAC")
	}
}

func TestGenerateSubkeys_RFC4493(t *testing.T) {
	key, _ := hex.DecodeString("2b7e151628aed2a6abf7158809cf4f3c")
	block, _ := aes.NewCipher(key)
	k1, k2 := generateSubkeys(block)
	if hex.EncodeToString(k1) != "fbeed618357133667c85e08f7236a8de" {
		t.Errorf("K1 = %s", hex.EncodeToString(k1))
	}
	if hex.EncodeToString(k2) != "f7ddac306ae266ccf90bc11ee46d513b" {
		t.Errorf("K2 = %s", hex.EncodeToString(k2))
	}
}

// Full 3-pass mutual auth simulation
func TestAuthState_FullFlow(t *testing.T) {
	key, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	pos, err := NewAuthState(0x00, key)
	if err != nil {
		t.Fatalf("NewAuthState: %v", err)
	}

	cardRndB := make([]byte, 16)
	for i := range cardRndB {
		cardRndB[i] = byte(i + 0x10)
	}
	cardBlock, _ := aes.NewCipher(key)
	encRndB := make([]byte, 16)
	cipher.NewCBCEncrypter(cardBlock, make([]byte, 16)).CryptBlocks(encRndB, cardRndB)

	step1, err := pos.ProcessAuthStep1(encRndB)
	if err != nil {
		t.Fatalf("Step1: %v", err)
	}
	if len(step1) != 32 {
		t.Fatalf("step1 len: %d", len(step1))
	}
	if !bytes.Equal(pos.RndB, cardRndB) {
		t.Error("RndB mismatch")
	}

	// Card decrypts step1 response
	cardIV := make([]byte, 16)
	copy(cardIV, encRndB)
	plaintext := make([]byte, 32)
	cipher.NewCBCDecrypter(cardBlock, cardIV).CryptBlocks(plaintext, step1)
	posRndA := plaintext[:16]
	rndBPrime := plaintext[16:]
	if !bytes.Equal(rndBPrime, rotateLeft(cardRndB)) {
		t.Error("RndB' mismatch")
	}

	// Card encrypts RndA'
	rndAPrime := rotateLeft(posRndA)
	lastBlock := make([]byte, 16)
	copy(lastBlock, step1[16:])
	encRndAPrime := make([]byte, 16)
	cipher.NewCBCEncrypter(cardBlock, lastBlock).CryptBlocks(encRndAPrime, rndAPrime)

	if err := pos.ProcessAuthStep2(encRndAPrime); err != nil {
		t.Fatalf("Step2: %v", err)
	}
	if len(pos.SessionKey) != 16 {
		t.Fatalf("session key len: %d", len(pos.SessionKey))
	}
	expSK := make([]byte, 16)
	copy(expSK[0:4], pos.RndA[0:4])
	copy(expSK[4:8], pos.RndB[0:4])
	copy(expSK[8:12], pos.RndA[12:16])
	copy(expSK[12:16], pos.RndB[12:16])
	if !bytes.Equal(pos.SessionKey, expSK) {
		t.Error("session key wrong")
	}
}

func TestAuthState_InvalidKey(t *testing.T) {
	if _, err := NewAuthState(0x00, []byte{0x01}); err == nil {
		t.Error("expected error")
	}
}

func TestAuthStep2_Mismatch(t *testing.T) {
	key, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	pos, _ := NewAuthState(0x00, key)
	fake := make([]byte, 16)
	for i := range fake {
		fake[i] = byte(i)
	}
	_, _ = pos.ProcessAuthStep1(fake)
	garbage := bytes.Repeat([]byte{0xFF}, 16)
	if err := pos.ProcessAuthStep2(garbage); err == nil {
		t.Error("expected auth failure")
	}
}

func TestCardMetadata_MarshalRoundtrip(t *testing.T) {
	orig := &CardMetadata{
		UID:          [7]byte{0x04, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66},
		CardType:     CardTypeStudent,
		IssueDate:    1700000000,
		ExpiryDate:   1860000000,
		IssuerRegion: 7,
	}
	data := orig.Marshal()
	if len(data) != 18 {
		t.Fatalf("len: %d", len(data))
	}
	rest, err := UnmarshalCardMetadata(data)
	if err != nil {
		t.Fatal(err)
	}
	if rest.UID != orig.UID {
		t.Error("UID")
	}
	if rest.CardType != orig.CardType {
		t.Error("CardType")
	}
	if rest.IssueDate != orig.IssueDate {
		t.Error("IssueDate")
	}
	if rest.ExpiryDate != orig.ExpiryDate {
		t.Error("ExpiryDate")
	}
	if rest.IssuerRegion != orig.IssuerRegion {
		t.Error("IssuerRegion")
	}
}

func TestCardMetadata_UnmarshalTooShort(t *testing.T) {
	if _, err := UnmarshalCardMetadata([]byte{1, 2, 3}); err == nil {
		t.Error("expected error")
	}
}

func TestCardMetadata_IsExpired(t *testing.T) {
	past := &CardMetadata{ExpiryDate: uint32(time.Now().Add(-24 * time.Hour).Unix())}
	if !past.IsExpired() {
		t.Error("should be expired")
	}
	future := &CardMetadata{ExpiryDate: uint32(time.Now().Add(365 * 24 * time.Hour).Unix())}
	if future.IsExpired() {
		t.Error("should not be expired")
	}
}

func TestCardMetadata_CardTypeName(t *testing.T) {
	for _, tt := range []struct {
		ct   byte
		want string
	}{
		{CardTypeGeneral, "general"},
		{CardTypeStudent, "student"},
		{CardTypeSenior, "senior"},
		{0xFF, "unknown(0xFF)"},
	} {
		if got := (&CardMetadata{CardType: tt.ct}).CardTypeName(); got != tt.want {
			t.Errorf("0x%02X: got %q, want %q", tt.ct, got, tt.want)
		}
	}
}

func TestTransactionRecord_MarshalRoundtrip(t *testing.T) {
	orig := &TransactionRecord{
		TxnID:          42,
		Timestamp:      1700000000,
		Amount:         -25000,
		TerminalID:     1001,
		RunningBalance: 75000,
		TxnType:        TxnTypePurchase,
		MAC:            [8]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF, 0x11, 0x22},
	}
	data := orig.Marshal()
	if len(data) != TransactionRecordSize {
		t.Fatalf("len: %d", len(data))
	}
	rest, err := UnmarshalTransactionRecord(data)
	if err != nil {
		t.Fatal(err)
	}
	if rest.TxnID != orig.TxnID || rest.Amount != orig.Amount || rest.MAC != orig.MAC {
		t.Error("field mismatch")
	}
}

func TestTransactionRecord_UnmarshalTooShort(t *testing.T) {
	if _, err := UnmarshalTransactionRecord(make([]byte, 10)); err == nil {
		t.Error("expected error")
	}
}

func TestTransactionRecord_MACInput(t *testing.T) {
	txn := &TransactionRecord{TxnID: 1, Amount: -5000, TxnType: TxnTypePurchase}
	if len(txn.MACInput()) != 21 {
		t.Errorf("MACInput len: %d", len(txn.MACInput()))
	}
}

func TestProvisionCard_Basic(t *testing.T) {
	cmk, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	mmk, _ := hex.DecodeString("FEDCBA9876543210FEDCBA9876543210")
	cfg := ProvisionConfig{
		CardUID:      [7]byte{0x04, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66},
		CardType:     CardTypeGeneral,
		IssueDate:    1700000000,
		ExpiryDate:   1860000000,
		IssuerRegion: 1,
	}
	cfg.UpperLimit, cfg.LowerLimit, cfg.MaxDebitPerTxn = CardLimits(CardTypeGeneral)
	res, err := ProvisionCard(cfg, cmk, mmk)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.CardKey) != 16 || len(res.MACKey) != 16 {
		t.Error("key lengths")
	}
	if len(res.APDUs) < 4 {
		t.Errorf("APDUs: %d", len(res.APDUs))
	}
	if res.APDUs[0][1] != CmdSelectApplication {
		t.Error("first not SelectApp")
	}
	if res.APDUs[len(res.APDUs)-1][1] != CmdChangeKey {
		t.Error("last not ChangeKey")
	}
}

func TestProvisionCard_WithBalance(t *testing.T) {
	cmk, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	mmk, _ := hex.DecodeString("FEDCBA9876543210FEDCBA9876543210")
	cfg := ProvisionConfig{
		CardUID:        [7]byte{0x04, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF},
		CardType:       CardTypeStudent,
		InitialBalance: 100000,
	}
	cfg.UpperLimit, cfg.LowerLimit, cfg.MaxDebitPerTxn = CardLimits(CardTypeStudent)
	res, err := ProvisionCard(cfg, cmk, mmk)
	if err != nil {
		t.Fatal(err)
	}
	hasCredit, hasCommit := false, false
	for _, a := range res.APDUs {
		if a[1] == CmdCredit {
			hasCredit = true
		}
		if a[1] == CmdCommitTransaction {
			hasCommit = true
		}
	}
	if !hasCredit {
		t.Error("no Credit")
	}
	if !hasCommit {
		t.Error("no Commit")
	}
}

func TestProvisionCard_UniqueKeys(t *testing.T) {
	cmk, _ := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	mmk, _ := hex.DecodeString("FEDCBA9876543210FEDCBA9876543210")
	r1, _ := ProvisionCard(ProvisionConfig{CardUID: [7]byte{0x04, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66}}, cmk, mmk)
	r2, _ := ProvisionCard(ProvisionConfig{CardUID: [7]byte{0x04, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}}, cmk, mmk)
	if bytes.Equal(r1.CardKey, r2.CardKey) {
		t.Error("same card keys")
	}
	if bytes.Equal(r1.MACKey, r2.MACKey) {
		t.Error("same MAC keys")
	}
}

func TestCardLimits_AllTypes(t *testing.T) {
	for _, tt := range []struct {
		ct                       byte
		upper, lower, maxDebit int32
	}{
		{CardTypeGeneral, 2_500_000, 0, 500_000},
		{CardTypeStudent, 1_000_000, 0, 200_000},
		{CardTypeSenior, 1_500_000, 0, 300_000},
		{0xFF, 1_000_000, 0, 200_000},
	} {
		u, l, m := CardLimits(tt.ct)
		if u != tt.upper || l != tt.lower || m != tt.maxDebit {
			t.Errorf("0x%02X: got %d/%d/%d", tt.ct, u, l, m)
		}
	}
}

func TestCreateApplicationAPDUs(t *testing.T) {
	apdus := CreateApplicationAPDUs(CardTypeGeneral)
	if len(apdus) < 5 {
		t.Fatalf("APDUs: %d", len(apdus))
	}
	if apdus[0][1] != CmdCreateApplication {
		t.Error("first not CreateApp")
	}
	if apdus[1][1] != CmdSelectApplication {
		t.Error("second not SelectApp")
	}
}

func TestVerifyCard_APDUs(t *testing.T) {
	apdus := VerifyCard()
	if len(apdus) != 5 {
		t.Fatalf("APDUs: %d", len(apdus))
	}
	expected := []byte{CmdSelectApplication, CmdReadData, CmdGetValue, CmdReadData, CmdReadRecords}
	for i, exp := range expected {
		if apdus[i][1] != exp {
			t.Errorf("[%d]: got 0x%02X, want 0x%02X", i, apdus[i][1], exp)
		}
	}
}
