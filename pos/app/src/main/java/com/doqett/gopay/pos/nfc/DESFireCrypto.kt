package com.doqett.gopay.pos.nfc

import java.nio.ByteBuffer
import java.nio.ByteOrder
import javax.crypto.Cipher
import javax.crypto.spec.SecretKeySpec

/**
 * AN10922-compliant AES key diversification and AES-CMAC computation.
 * Matches Go server pkg/desfire/crypto.go exactly.
 */
object DESFireCrypto {

    private const val AES_BLOCK_SIZE = 16

    /**
     * Derive per-card key from master key using AN10922.
     * Input: [0x01] || UID (7 bytes) || padding to 16 bytes.
     */
    fun diversifyKey(masterKey: ByteArray, uid: ByteArray): ByteArray {
        require(masterKey.size == 16) { "Master key must be 16 bytes" }
        require(uid.size == 7) { "UID must be 7 bytes" }

        val input = ByteArray(AES_BLOCK_SIZE)
        input[0] = 0x01
        uid.copyInto(input, 1)
        // Remaining bytes are zero (padding)

        return aesCmac(masterKey, input)
    }

    /**
     * Compute 8-byte truncated transaction MAC.
     * MAC is over bytes 0-20 of transaction record (TxnID through TxnType).
     */
    fun transactionMAC(macKey: ByteArray, data: ByteArray): ByteArray {
        val fullMac = aesCmac(macKey, data)
        return fullMac.copyOfRange(0, 8)
    }

    /**
     * AES-CMAC (RFC 4493) using AES-128.
     * Returns 16-byte MAC.
     */
    fun aesCmac(key: ByteArray, message: ByteArray): ByteArray {
        require(key.size == 16) { "AES key must be 16 bytes" }

        val cipher = Cipher.getInstance("AES/ECB/NoPadding")
        val keySpec = SecretKeySpec(key, "AES")
        cipher.init(Cipher.ENCRYPT_MODE, keySpec)

        // Generate subkeys K1, K2
        val zeroBlock = ByteArray(AES_BLOCK_SIZE)
        val l = cipher.doFinal(zeroBlock)
        val k1 = generateSubKey(l)
        val k2 = generateSubKey(k1)

        // Split message into blocks
        val numBlocks = if (message.isEmpty()) 1 else (message.size + AES_BLOCK_SIZE - 1) / AES_BLOCK_SIZE
        val lastBlockComplete = message.isNotEmpty() && (message.size % AES_BLOCK_SIZE == 0)

        val lastBlock = ByteArray(AES_BLOCK_SIZE)
        val lastBlockStart = (numBlocks - 1) * AES_BLOCK_SIZE
        if (lastBlockComplete) {
            message.copyInto(lastBlock, 0, lastBlockStart, message.size)
            xorInPlace(lastBlock, k1)
        } else {
            // Pad with 10*
            val remaining = if (message.isEmpty()) 0 else message.size - lastBlockStart
            if (remaining > 0) {
                message.copyInto(lastBlock, 0, lastBlockStart, message.size)
            }
            lastBlock[remaining] = 0x80.toByte()
            // Rest is already zero
            xorInPlace(lastBlock, k2)
        }

        // CBC-MAC
        var x = ByteArray(AES_BLOCK_SIZE)
        for (i in 0 until numBlocks - 1) {
            val block = message.copyOfRange(i * AES_BLOCK_SIZE, (i + 1) * AES_BLOCK_SIZE)
            xorInPlace(block, x)
            x = cipher.doFinal(block)
        }
        xorInPlace(lastBlock, x)
        return cipher.doFinal(lastBlock)
    }

    private fun generateSubKey(input: ByteArray): ByteArray {
        val output = ByteArray(AES_BLOCK_SIZE)
        val carry = (input[0].toInt() and 0x80) != 0

        for (i in 0 until AES_BLOCK_SIZE - 1) {
            output[i] = ((input[i].toInt() and 0xFF shl 1) or
                    (input[i + 1].toInt() and 0xFF ushr 7)).toByte()
        }
        output[AES_BLOCK_SIZE - 1] = (input[AES_BLOCK_SIZE - 1].toInt() and 0xFF shl 1).toByte()

        if (carry) {
            output[AES_BLOCK_SIZE - 1] = (output[AES_BLOCK_SIZE - 1].toInt() xor 0x87).toByte()
        }
        return output
    }

    private fun xorInPlace(target: ByteArray, source: ByteArray) {
        for (i in target.indices) {
            target[i] = (target[i].toInt() xor source[i].toInt()).toByte()
        }
    }
}
