package com.doqett.gopay.pos.nfc

import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_ABORT_TRANSACTION
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_AUTHENTICATE_AES
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_COMMIT_TRANSACTION
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_CREDIT
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_DEBIT
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_GET_VALUE
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_READ_DATA
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_READ_RECORDS
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_SELECT_APPLICATION
import com.doqett.gopay.pos.nfc.DESFireConstants.CMD_WRITE_DATA
import com.doqett.gopay.pos.nfc.DESFireConstants.STATUS_OK
import java.nio.ByteBuffer
import java.nio.ByteOrder

/**
 * Builds ISO 7816-4 wrapped APDU commands for DESFire EV2/EV3.
 *
 * Format: [0x90] [CMD] [0x00] [0x00] [Lc] [Data...] [0x00]
 */
object DESFireAPDU {

    /** Select application by 3-byte AID. */
    fun selectApplication(appId: ByteArray): ByteArray {
        require(appId.size == 3) { "AID must be 3 bytes" }
        return wrapCommand(CMD_SELECT_APPLICATION, appId)
    }

    /** Begin AES authentication with key number. */
    fun authenticateAES(keyNo: Byte): ByteArray {
        return wrapCommand(CMD_AUTHENTICATE_AES, byteArrayOf(keyNo))
    }

    /** Read value file (balance). Returns 4-byte signed int32 LE. */
    fun getValue(fileNo: Byte): ByteArray {
        return wrapCommand(CMD_GET_VALUE, byteArrayOf(fileNo))
    }

    /** Debit from value file. Amount in paisa as positive int32 LE. */
    fun debit(fileNo: Byte, amount: Int): ByteArray {
        require(amount > 0) { "Debit amount must be positive" }
        val data = ByteBuffer.allocate(5).order(ByteOrder.LITTLE_ENDIAN)
            .put(fileNo)
            .putInt(amount)
            .array()
        return wrapCommand(CMD_DEBIT, data)
    }

    /** Credit to value file. Amount in paisa as positive int32 LE. */
    fun credit(fileNo: Byte, amount: Int): ByteArray {
        require(amount > 0) { "Credit amount must be positive" }
        val data = ByteBuffer.allocate(5).order(ByteOrder.LITTLE_ENDIAN)
            .put(fileNo)
            .putInt(amount)
            .array()
        return wrapCommand(CMD_CREDIT, data)
    }

    /** Commit pending transaction on card. */
    fun commitTransaction(): ByteArray {
        return wrapCommand(CMD_COMMIT_TRANSACTION, byteArrayOf())
    }

    /** Abort pending transaction on card. */
    fun abortTransaction(): ByteArray {
        return wrapCommand(CMD_ABORT_TRANSACTION, byteArrayOf())
    }

    /** Read standard data file (metadata, blacklist version). */
    fun readData(fileNo: Byte, offset: Int, length: Int): ByteArray {
        val data = ByteBuffer.allocate(7).order(ByteOrder.LITTLE_ENDIAN)
            .put(fileNo)
            .put((offset and 0xFF).toByte())
            .put(((offset shr 8) and 0xFF).toByte())
            .put(((offset shr 16) and 0xFF).toByte())
            .put((length and 0xFF).toByte())
            .put(((length shr 8) and 0xFF).toByte())
            .put(((length shr 16) and 0xFF).toByte())
            .array()
        return wrapCommand(CMD_READ_DATA, data)
    }

    /** Write standard data file. */
    fun writeData(fileNo: Byte, offset: Int, payload: ByteArray): ByteArray {
        val header = ByteBuffer.allocate(7).order(ByteOrder.LITTLE_ENDIAN)
            .put(fileNo)
            .put((offset and 0xFF).toByte())
            .put(((offset shr 8) and 0xFF).toByte())
            .put(((offset shr 16) and 0xFF).toByte())
            .put((payload.size and 0xFF).toByte())
            .put(((payload.size shr 8) and 0xFF).toByte())
            .put(((payload.size shr 16) and 0xFF).toByte())
            .array()
        return wrapCommand(CMD_WRITE_DATA, header + payload)
    }

    /** Read cyclic record file (transaction log). */
    fun readRecords(fileNo: Byte, offset: Int, count: Int): ByteArray {
        val data = ByteBuffer.allocate(7).order(ByteOrder.LITTLE_ENDIAN)
            .put(fileNo)
            .put((offset and 0xFF).toByte())
            .put(((offset shr 8) and 0xFF).toByte())
            .put(((offset shr 16) and 0xFF).toByte())
            .put((count and 0xFF).toByte())
            .put(((count shr 8) and 0xFF).toByte())
            .put(((count shr 16) and 0xFF).toByte())
            .array()
        return wrapCommand(CMD_READ_RECORDS, data)
    }

    /**
     * Send additional frame (for multi-part responses).
     * Used when card returns STATUS_ADDITIONAL_FRAME.
     */
    fun additionalFrame(): ByteArray {
        return wrapCommand(0xAF.toByte(), byteArrayOf())
    }

    /** Wrap a DESFire native command in ISO 7816-4 format. */
    private fun wrapCommand(cmd: Byte, data: ByteArray): ByteArray {
        return if (data.isEmpty()) {
            byteArrayOf(0x90.toByte(), cmd, 0x00, 0x00, 0x00)
        } else {
            byteArrayOf(0x90.toByte(), cmd, 0x00, 0x00, data.size.toByte()) + data + byteArrayOf(0x00)
        }
    }
}

/** Parsed DESFire response with status and data. */
data class DESFireResponse(
    val data: ByteArray,
    val sw1: Byte,
    val sw2: Byte,
) {
    val isSuccess: Boolean get() = sw1 == 0x91.toByte() && sw2 == STATUS_OK
    val needsAdditionalFrame: Boolean get() = sw1 == 0x91.toByte() && sw2 == 0xAF.toByte()

    val statusDescription: String
        get() = when (sw2) {
            STATUS_OK -> "OK"
            0xAF.toByte() -> "Additional frame"
            0xAE.toByte() -> "Authentication error"
            0x9D.toByte() -> "Permission denied"
            0xBE.toByte() -> "Boundary error (limit exceeded)"
            0x1E.toByte() -> "Integrity error (MAC failed)"
            else -> "Unknown (${String.format("%02X", sw2)})"
        }

    companion object {
        fun parse(raw: ByteArray): DESFireResponse {
            require(raw.size >= 2) { "Response too short: ${raw.size} bytes" }
            return DESFireResponse(
                data = raw.copyOfRange(0, raw.size - 2),
                sw1 = raw[raw.size - 2],
                sw2 = raw[raw.size - 1],
            )
        }
    }

    override fun equals(other: Any?): Boolean {
        if (this === other) return true
        if (other !is DESFireResponse) return false
        return data.contentEquals(other.data) && sw1 == other.sw1 && sw2 == other.sw2
    }

    override fun hashCode(): Int = data.contentHashCode() * 31 + sw1 * 7 + sw2
}
