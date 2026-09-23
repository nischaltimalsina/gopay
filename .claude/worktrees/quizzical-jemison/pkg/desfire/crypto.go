package desfire

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

// DiversifyKey implements AN10922 key diversification using AES-CMAC.
// masterKey is the 16-byte master key (e.g., CARD_MASTER_KEY).
// uid is the card UID (7 bytes) or device ID for terminal keys.
// Returns a 16-byte diversified key unique to this UID.
func DiversifyKey(masterKey []byte, uid []byte) ([]byte, error) {
	if len(masterKey) != 16 {
		return nil, fmt.Errorf("master key must be 16 bytes, got %d", len(masterKey))
	}
	if len(uid) == 0 {
		return nil, fmt.Errorf("UID must not be empty")
	}

	// AN10922 diversification input:
	// [0x01] || UID || padding to 16 bytes
	// The 0x01 prefix is the diversification constant per AN10922
	divInput := make([]byte, 0, 32)
	divInput = append(divInput, 0x01) // Diversification constant
	divInput = append(divInput, uid...)

	// Pad to AES block boundary (16 bytes) per CMAC spec
	for len(divInput)%16 != 0 {
		divInput = append(divInput, 0x00)
	}

	// Compute AES-CMAC over the diversification input
	mac, err := AESCMAC(masterKey, divInput)
	if err != nil {
		return nil, fmt.Errorf("computing diversified key: %w", err)
	}

	return mac, nil
}

// AESCMAC computes a 16-byte AES-CMAC over the given message.
// Implements RFC 4493 (NIST SP 800-38B).
func AESCMAC(key, message []byte) ([]byte, error) {
	if len(key) != 16 {
		return nil, fmt.Errorf("key must be 16 bytes, got %d", len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("creating AES cipher: %w", err)
	}

	// Step 1: Generate subkeys K1, K2
	k1, k2 := generateSubkeys(block)

	// Step 2: Determine number of blocks
	n := (len(message) + 15) / 16
	if n == 0 {
		n = 1
	}

	// Step 3: Process blocks
	var lastBlock []byte
	if len(message)%16 == 0 && len(message) > 0 {
		// Complete last block: XOR with K1
		lastBlock = make([]byte, 16)
		copy(lastBlock, message[(n-1)*16:])
		xorBytes(lastBlock, k1)
	} else {
		// Incomplete last block: pad and XOR with K2
		lastBlock = make([]byte, 16)
		remaining := len(message) - (n-1)*16
		if remaining > 0 {
			copy(lastBlock, message[(n-1)*16:])
		}
		lastBlock[remaining] = 0x80 // Padding: 10* per ISO/IEC 9797-1 Method 2
		xorBytes(lastBlock, k2)
	}

	// Step 4: CBC-MAC
	x := make([]byte, 16) // Zero IV
	for i := 0; i < n-1; i++ {
		y := make([]byte, 16)
		copy(y, message[i*16:(i+1)*16])
		xorBytes(y, x)
		block.Encrypt(x, y)
	}

	// Process last block
	y := make([]byte, 16)
	copy(y, lastBlock)
	xorBytes(y, x)
	mac := make([]byte, 16)
	block.Encrypt(mac, y)

	return mac, nil
}

// TransactionMAC computes an 8-byte AES-CMAC (truncated) over transaction data.
// macKey is the per-card MAC key (derived from MAC_MASTER_KEY + card UID).
// data is the concatenated transaction fields.
func TransactionMAC(macKey, data []byte) ([]byte, error) {
	fullMAC, err := AESCMAC(macKey, data)
	if err != nil {
		return nil, fmt.Errorf("computing transaction MAC: %w", err)
	}
	// Truncate to 8 bytes as per DESFire transaction MAC spec
	return fullMAC[:8], nil
}

// generateSubkeys derives K1 and K2 from the AES cipher block per RFC 4493.
func generateSubkeys(block cipher.Block) (k1, k2 []byte) {
	const rb = 0x87 // Constant for 128-bit block size

	// L = E(K, 0^128)
	l := make([]byte, 16)
	block.Encrypt(l, make([]byte, 16))

	// K1 = L << 1 (with conditional XOR)
	k1 = shiftLeft(l)
	if l[0]&0x80 != 0 {
		k1[15] ^= rb
	}

	// K2 = K1 << 1 (with conditional XOR)
	k2 = shiftLeft(k1)
	if k1[0]&0x80 != 0 {
		k2[15] ^= rb
	}

	return k1, k2
}

// shiftLeft shifts a 16-byte slice left by 1 bit.
func shiftLeft(data []byte) []byte {
	result := make([]byte, len(data))
	for i := 0; i < len(data)-1; i++ {
		result[i] = (data[i] << 1) | (data[i+1] >> 7)
	}
	result[len(data)-1] = data[len(data)-1] << 1
	return result
}

// xorBytes XORs src into dst in place.
func xorBytes(dst, src []byte) {
	for i := range dst {
		if i < len(src) {
			dst[i] ^= src[i]
		}
	}
}
