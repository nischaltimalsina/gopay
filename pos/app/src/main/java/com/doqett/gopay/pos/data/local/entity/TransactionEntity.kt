package com.doqett.gopay.pos.data.local.entity

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey

@Entity(
    tableName = "transactions",
    indices = [
        Index("card_uid"),
        Index("sync_status"),
        Index("created_at"),
    ]
)
data class TransactionEntity(
    @PrimaryKey(autoGenerate = true)
    val id: Long = 0,

    @ColumnInfo(name = "card_uid")
    val cardUid: String,

    /** Amount in paisa. Negative for debit, positive for credit. */
    @ColumnInfo(name = "amount")
    val amount: Int,

    /** TXN_TYPE_PURCHASE, TXN_TYPE_TOPUP, etc. */
    @ColumnInfo(name = "txn_type")
    val txnType: Int,

    /** 8-byte AES-CMAC hex string */
    @ColumnInfo(name = "mac")
    val mac: String,

    /** Card-side transaction counter */
    @ColumnInfo(name = "card_counter")
    val cardCounter: Long,

    @ColumnInfo(name = "terminal_id")
    val terminalId: Long,

    /** Balance after transaction */
    @ColumnInfo(name = "running_balance")
    val runningBalance: Int,

    /** Unix epoch seconds */
    @ColumnInfo(name = "created_at")
    val createdAt: Long,

    /** 0 = pending, 1 = synced, 2 = rejected */
    @ColumnInfo(name = "sync_status")
    val syncStatus: Int = SYNC_PENDING,

    /** Server-assigned ID after sync */
    @ColumnInfo(name = "server_id")
    val serverId: String? = null,

    /** Error message if rejected */
    @ColumnInfo(name = "sync_error")
    val syncError: String? = null,

    @ColumnInfo(name = "synced_at")
    val syncedAt: Long? = null,
) {
    companion object {
        const val SYNC_PENDING = 0
        const val SYNC_SYNCED = 1
        const val SYNC_REJECTED = 2
    }
}
