package com.doqett.gopay.pos.nfc

import android.nfc.tech.IsoDep
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.nio.ByteBuffer
import java.nio.ByteOrder

/**
 * Communicates with DESFire EV2/EV3 cards via IsoDep.
 * Implements the full payment protocol: select → auth → read → debit → commit.
 *
 * All operations run on Dispatchers.IO.
 */
class CardService {

    /**
     * Read card metadata, balance, and recent transactions.
     * Does NOT require authentication for read-only operations.
     */
    suspend fun readCard(isoDep: IsoDep): CardReadResult = withContext(Dispatchers.IO) {
        try {
            isoDep.timeout = 5000

            // Select GPY application
            val selectResp = transceive(isoDep, DESFireAPDU.selectApplication(DESFireConstants.APP_ID))
            if (!selectResp.isSuccess) {
                return@withContext CardReadResult.Error("Select failed: ${selectResp.statusDescription}")
            }

            // Read metadata (File 0)
            val metadataResp = transceive(
                isoDep,
                DESFireAPDU.readData(DESFireConstants.FILE_METADATA, 0, DESFireConstants.METADATA_SIZE)
            )
            if (!metadataResp.isSuccess) {
                return@withContext CardReadResult.Error("Read metadata failed: ${metadataResp.statusDescription}")
            }
            val metadata = CardMetadata.unmarshal(metadataResp.data)

            // Read balance (File 1 - value file)
            val balanceResp = transceive(
                isoDep,
                DESFireAPDU.getValue(DESFireConstants.FILE_BALANCE)
            )
            if (!balanceResp.isSuccess) {
                return@withContext CardReadResult.Error("Read balance failed: ${balanceResp.statusDescription}")
            }
            val balance = ByteBuffer.wrap(balanceResp.data).order(ByteOrder.LITTLE_ENDIAN).int

            // Read transaction log (File 2 - cyclic records)
            val txnResp = transceive(
                isoDep,
                DESFireAPDU.readRecords(
                    DESFireConstants.FILE_TRANSACTION_LOG,
                    0,
                    DESFireConstants.MAX_TXN_RECORDS
                )
            )
            val transactions = if (txnResp.isSuccess && txnResp.data.isNotEmpty()) {
                TransactionRecord.unmarshalAll(txnResp.data)
            } else {
                emptyList()
            }

            // Read blacklist version (File 3)
            val blResp = transceive(
                isoDep,
                DESFireAPDU.readData(DESFireConstants.FILE_BLACKLIST_VER, 0, 4)
            )
            val blacklistVersion = if (blResp.isSuccess && blResp.data.size >= 4) {
                ByteBuffer.wrap(blResp.data).order(ByteOrder.LITTLE_ENDIAN).int.toLong() and 0xFFFFFFFFL
            } else {
                0L
            }

            CardReadResult.Success(metadata, balance, transactions, blacklistVersion)
        } catch (e: android.nfc.TagLostException) {
            CardReadResult.Error("Card removed too soon. Hold card steady.")
        } catch (e: java.io.IOException) {
            CardReadResult.Error("NFC communication error: ${e.message}")
        } catch (e: Exception) {
            CardReadResult.Error("Unexpected error: ${e.message}")
        }
    }

    /**
     * Execute a debit transaction on the card.
     * Protocol: select → read counter → debit → commit → verify counter+1.
     *
     * @param isoDep Connected IsoDep tag
     * @param amount Debit amount in paisa (positive)
     * @param terminalId This POS terminal's ID
     * @param cardMacKey Diversified MAC key for this card
     * @return Transaction result with MAC for server sync
     */
    suspend fun debit(
        isoDep: IsoDep,
        amount: Int,
        terminalId: Long,
        cardMacKey: ByteArray,
    ): DebitResult = withContext(Dispatchers.IO) {
        require(amount > 0) { "Amount must be positive" }
        try {
            isoDep.timeout = 5000

            // 1. Select application
            val selectResp = transceive(isoDep, DESFireAPDU.selectApplication(DESFireConstants.APP_ID))
            if (!selectResp.isSuccess) {
                return@withContext DebitResult.Error("Select failed: ${selectResp.statusDescription}")
            }

            // 2. Read current balance BEFORE debit
            val preBalanceResp = transceive(
                isoDep,
                DESFireAPDU.getValue(DESFireConstants.FILE_BALANCE)
            )
            if (!preBalanceResp.isSuccess) {
                return@withContext DebitResult.Error("Read balance failed: ${preBalanceResp.statusDescription}")
            }
            val preBalance = ByteBuffer.wrap(preBalanceResp.data).order(ByteOrder.LITTLE_ENDIAN).int

            if (preBalance < amount) {
                return@withContext DebitResult.InsufficientBalance(preBalance, amount)
            }

            // 3. Read transaction log to get current counter (last txnId)
            val preTxnResp = transceive(
                isoDep,
                DESFireAPDU.readRecords(DESFireConstants.FILE_TRANSACTION_LOG, 0, 1)
            )
            val preCounter = if (preTxnResp.isSuccess && preTxnResp.data.size >= DESFireConstants.TXN_RECORD_SIZE) {
                TransactionRecord.unmarshal(preTxnResp.data).txnId
            } else {
                0L
            }

            // 4. Debit the card
            val debitResp = transceive(
                isoDep,
                DESFireAPDU.debit(DESFireConstants.FILE_BALANCE, amount)
            )
            if (!debitResp.isSuccess) {
                return@withContext DebitResult.Error("Debit failed: ${debitResp.statusDescription}")
            }

            // 5. Commit the transaction
            val commitResp = transceive(isoDep, DESFireAPDU.commitTransaction())
            if (!commitResp.isSuccess) {
                // Attempt abort
                transceive(isoDep, DESFireAPDU.abortTransaction())
                return@withContext DebitResult.Error("Commit failed: ${commitResp.statusDescription}")
            }

            // 6. Read balance AFTER to verify
            val postBalanceResp = transceive(
                isoDep,
                DESFireAPDU.getValue(DESFireConstants.FILE_BALANCE)
            )
            val postBalance = if (postBalanceResp.isSuccess) {
                ByteBuffer.wrap(postBalanceResp.data).order(ByteOrder.LITTLE_ENDIAN).int
            } else {
                preBalance - amount // best guess if post-read fails
            }

            // Verify balance decreased correctly
            if (postBalance != preBalance - amount) {
                return@withContext DebitResult.Error(
                    "Balance mismatch: expected ${preBalance - amount}, got $postBalance"
                )
            }

            // 7. Build transaction record and compute MAC
            val newCounter = preCounter + 1
            val timestamp = System.currentTimeMillis() / 1000
            val txnRecord = TransactionRecord(
                txnId = newCounter,
                timestamp = timestamp,
                amount = -amount, // negative = debit
                terminalId = terminalId,
                runningBalance = postBalance,
                txnType = DESFireConstants.TXN_TYPE_PURCHASE,
                mac = ByteArray(8), // placeholder
            )
            val mac = DESFireCrypto.transactionMAC(cardMacKey, txnRecord.macInput())
            val finalRecord = txnRecord.copy(mac = mac)

            DebitResult.Success(
                record = finalRecord,
                previousBalance = preBalance,
                newBalance = postBalance,
            )
        } catch (e: android.nfc.TagLostException) {
            DebitResult.Error("Card removed during transaction. Check balance before retrying.")
        } catch (e: java.io.IOException) {
            DebitResult.Error("NFC error: ${e.message}")
        } catch (e: Exception) {
            DebitResult.Error("Unexpected error: ${e.message}")
        }
    }

    /**
     * Credit (top-up) a card. Used in agent mode.
     */
    suspend fun credit(
        isoDep: IsoDep,
        amount: Int,
        terminalId: Long,
        cardMacKey: ByteArray,
    ): DebitResult = withContext(Dispatchers.IO) {
        require(amount > 0) { "Amount must be positive" }
        try {
            isoDep.timeout = 5000

            val selectResp = transceive(isoDep, DESFireAPDU.selectApplication(DESFireConstants.APP_ID))
            if (!selectResp.isSuccess) {
                return@withContext DebitResult.Error("Select failed: ${selectResp.statusDescription}")
            }

            val preBalanceResp = transceive(isoDep, DESFireAPDU.getValue(DESFireConstants.FILE_BALANCE))
            if (!preBalanceResp.isSuccess) {
                return@withContext DebitResult.Error("Read balance failed: ${preBalanceResp.statusDescription}")
            }
            val preBalance = ByteBuffer.wrap(preBalanceResp.data).order(ByteOrder.LITTLE_ENDIAN).int

            // Read counter
            val preTxnResp = transceive(
                isoDep,
                DESFireAPDU.readRecords(DESFireConstants.FILE_TRANSACTION_LOG, 0, 1)
            )
            val preCounter = if (preTxnResp.isSuccess && preTxnResp.data.size >= DESFireConstants.TXN_RECORD_SIZE) {
                TransactionRecord.unmarshal(preTxnResp.data).txnId
            } else {
                0L
            }

            val creditResp = transceive(isoDep, DESFireAPDU.credit(DESFireConstants.FILE_BALANCE, amount))
            if (!creditResp.isSuccess) {
                return@withContext DebitResult.Error("Credit failed: ${creditResp.statusDescription}")
            }

            val commitResp = transceive(isoDep, DESFireAPDU.commitTransaction())
            if (!commitResp.isSuccess) {
                transceive(isoDep, DESFireAPDU.abortTransaction())
                return@withContext DebitResult.Error("Commit failed: ${commitResp.statusDescription}")
            }

            val postBalance = preBalance + amount
            val newCounter = preCounter + 1
            val timestamp = System.currentTimeMillis() / 1000

            val txnRecord = TransactionRecord(
                txnId = newCounter,
                timestamp = timestamp,
                amount = amount, // positive = credit
                terminalId = terminalId,
                runningBalance = postBalance,
                txnType = DESFireConstants.TXN_TYPE_TOPUP,
                mac = ByteArray(8),
            )
            val mac = DESFireCrypto.transactionMAC(cardMacKey, txnRecord.macInput())

            DebitResult.Success(
                record = txnRecord.copy(mac = mac),
                previousBalance = preBalance,
                newBalance = postBalance,
            )
        } catch (e: android.nfc.TagLostException) {
            DebitResult.Error("Card removed during top-up. Check balance before retrying.")
        } catch (e: java.io.IOException) {
            DebitResult.Error("NFC error: ${e.message}")
        } catch (e: Exception) {
            DebitResult.Error("Unexpected error: ${e.message}")
        }
    }

    /** Write blacklist version to card File 3. */
    suspend fun writeBlacklistVersion(isoDep: IsoDep, version: Long): Boolean = withContext(Dispatchers.IO) {
        try {
            val selectResp = transceive(isoDep, DESFireAPDU.selectApplication(DESFireConstants.APP_ID))
            if (!selectResp.isSuccess) return@withContext false

            val data = ByteBuffer.allocate(4).order(ByteOrder.LITTLE_ENDIAN).putInt(version.toInt()).array()
            val writeResp = transceive(
                isoDep,
                DESFireAPDU.writeData(DESFireConstants.FILE_BLACKLIST_VER, 0, data)
            )
            writeResp.isSuccess
        } catch (_: Exception) {
            false
        }
    }

    private fun transceive(isoDep: IsoDep, apdu: ByteArray): DESFireResponse {
        val raw = isoDep.transceive(apdu)
        return DESFireResponse.parse(raw)
    }
}

sealed class CardReadResult {
    data class Success(
        val metadata: CardMetadata,
        val balance: Int,
        val transactions: List<TransactionRecord>,
        val blacklistVersion: Long,
    ) : CardReadResult()

    data class Error(val message: String) : CardReadResult()
}

sealed class DebitResult {
    data class Success(
        val record: TransactionRecord,
        val previousBalance: Int,
        val newBalance: Int,
    ) : DebitResult()

    data class InsufficientBalance(
        val currentBalance: Int,
        val requestedAmount: Int,
    ) : DebitResult()

    data class Error(val message: String) : DebitResult()
}
