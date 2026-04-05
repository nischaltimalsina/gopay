package com.doqett.gopay.pos.nfc

import java.nio.ByteBuffer
import java.nio.ByteOrder

/**
 * Card metadata from DESFire File 0 (18 bytes).
 * Binary layout matches Go pkg/desfire/card.go CardMetadata.
 */
data class CardMetadata(
    val uid: ByteArray,       // 7 bytes [0:7]
    val cardType: Byte,       // 1 byte  [7]    0x01=General, 0x02=Student, 0x03=Senior
    val issueDate: Long,      // 4 bytes [8:12]  uint32 LE unix timestamp
    val expiryDate: Long,     // 4 bytes [12:16] uint32 LE unix timestamp
    val issuerRegion: Int,    // 2 bytes [16:18] uint16 LE
) {
    val uidHex: String get() = uid.joinToString("") { String.format("%02X", it) }

    val cardTypeName: String
        get() = when (cardType) {
            DESFireConstants.CARD_TYPE_GENERAL -> "General"
            DESFireConstants.CARD_TYPE_STUDENT -> "Student"
            DESFireConstants.CARD_TYPE_SENIOR -> "Senior"
            else -> "Unknown"
        }

    fun marshal(): ByteArray {
        val buf = ByteBuffer.allocate(DESFireConstants.METADATA_SIZE).order(ByteOrder.LITTLE_ENDIAN)
        buf.put(uid)
        buf.put(cardType)
        buf.putInt(issueDate.toInt())
        buf.putInt(expiryDate.toInt())
        buf.putShort(issuerRegion.toShort())
        return buf.array()
    }

    companion object {
        fun unmarshal(data: ByteArray): CardMetadata {
            require(data.size >= DESFireConstants.METADATA_SIZE) {
                "Metadata too short: ${data.size} bytes, need ${DESFireConstants.METADATA_SIZE}"
            }
            val buf = ByteBuffer.wrap(data).order(ByteOrder.LITTLE_ENDIAN)
            val uid = ByteArray(7)
            buf.get(uid)
            return CardMetadata(
                uid = uid,
                cardType = buf.get(),
                issueDate = buf.int.toLong() and 0xFFFFFFFFL,
                expiryDate = buf.int.toLong() and 0xFFFFFFFFL,
                issuerRegion = buf.short.toInt() and 0xFFFF,
            )
        }
    }

    override fun equals(other: Any?): Boolean {
        if (this === other) return true
        if (other !is CardMetadata) return false
        return uid.contentEquals(other.uid) && cardType == other.cardType
    }

    override fun hashCode(): Int = uid.contentHashCode() * 31 + cardType
}

/**
 * Transaction record from DESFire File 2 (32 bytes).
 * Binary layout matches Go pkg/desfire/card.go TransactionRecord.
 */
data class TransactionRecord(
    val txnId: Long,          // 4 bytes [0:4]   uint32 LE
    val timestamp: Long,      // 4 bytes [4:8]   uint32 LE unix seconds
    val amount: Int,          // 4 bytes [8:12]  int32 LE (signed: negative=debit)
    val terminalId: Long,     // 4 bytes [12:16] uint32 LE
    val runningBalance: Int,  // 4 bytes [16:20] int32 LE
    val txnType: Byte,        // 1 byte  [20]    0x01=purchase, 0x02=topup, 0x03=refund
    val mac: ByteArray,       // 8 bytes [21:29]
) {
    val txnTypeName: String
        get() = when (txnType) {
            DESFireConstants.TXN_TYPE_PURCHASE -> "Purchase"
            DESFireConstants.TXN_TYPE_TOPUP -> "Top-up"
            DESFireConstants.TXN_TYPE_REFUND -> "Refund"
            else -> "Unknown"
        }

    val macHex: String get() = mac.joinToString("") { String.format("%02X", it) }

    val isEmpty: Boolean get() = txnId == 0L && timestamp == 0L && amount == 0

    fun marshal(): ByteArray {
        val buf = ByteBuffer.allocate(DESFireConstants.TXN_RECORD_SIZE).order(ByteOrder.LITTLE_ENDIAN)
        buf.putInt(txnId.toInt())
        buf.putInt(timestamp.toInt())
        buf.putInt(amount)
        buf.putInt(terminalId.toInt())
        buf.putInt(runningBalance)
        buf.put(txnType)
        buf.put(mac)
        buf.put(ByteArray(3)) // padding
        return buf.array()
    }

    /** Bytes 0-20 used for MAC computation. */
    fun macInput(): ByteArray = marshal().copyOfRange(0, 21)

    companion object {
        fun unmarshal(data: ByteArray): TransactionRecord {
            require(data.size >= DESFireConstants.TXN_RECORD_SIZE) {
                "Transaction record too short: ${data.size} bytes, need ${DESFireConstants.TXN_RECORD_SIZE}"
            }
            val buf = ByteBuffer.wrap(data).order(ByteOrder.LITTLE_ENDIAN)
            val mac = ByteArray(DESFireConstants.MAC_SIZE)
            return TransactionRecord(
                txnId = buf.int.toLong() and 0xFFFFFFFFL,
                timestamp = buf.int.toLong() and 0xFFFFFFFFL,
                amount = buf.int,
                terminalId = buf.int.toLong() and 0xFFFFFFFFL,
                runningBalance = buf.int,
                txnType = buf.get(),
                mac = mac.also { buf.get(it) },
            )
        }

        fun unmarshalAll(data: ByteArray): List<TransactionRecord> {
            val records = mutableListOf<TransactionRecord>()
            var offset = 0
            while (offset + DESFireConstants.TXN_RECORD_SIZE <= data.size) {
                val record = unmarshal(data.copyOfRange(offset, offset + DESFireConstants.TXN_RECORD_SIZE))
                if (record.isEmpty) break
                records.add(record)
                offset += DESFireConstants.TXN_RECORD_SIZE
            }
            return records
        }
    }

    override fun equals(other: Any?): Boolean {
        if (this === other) return true
        if (other !is TransactionRecord) return false
        return txnId == other.txnId && timestamp == other.timestamp && amount == other.amount
    }

    override fun hashCode(): Int = (txnId * 31 + timestamp * 7 + amount).toInt()
}
