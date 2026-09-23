package com.doqett.gopay.pos.data.local.dao

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.Query
import com.doqett.gopay.pos.data.local.entity.TransactionEntity
import kotlinx.coroutines.flow.Flow

@Dao
interface TransactionDao {

    @Insert
    suspend fun insert(txn: TransactionEntity): Long

    @Query("SELECT * FROM transactions WHERE sync_status = 0 ORDER BY created_at ASC")
    suspend fun getUnsynced(): List<TransactionEntity>

    @Query("SELECT COUNT(*) FROM transactions WHERE sync_status = 0")
    fun getUnsyncedCount(): Flow<Int>

    @Query("UPDATE transactions SET sync_status = 1, server_id = :serverId, synced_at = :syncedAt WHERE id = :id")
    suspend fun markSynced(id: Long, serverId: String, syncedAt: Long)

    @Query("UPDATE transactions SET sync_status = 2, sync_error = :error WHERE id = :id")
    suspend fun markRejected(id: Long, error: String)

    @Query("SELECT * FROM transactions WHERE card_uid = :cardUid ORDER BY created_at DESC LIMIT :limit")
    suspend fun getByCardUid(cardUid: String, limit: Int = 50): List<TransactionEntity>

    @Query("SELECT * FROM transactions ORDER BY created_at DESC LIMIT :limit")
    suspend fun getRecent(limit: Int = 100): List<TransactionEntity>

    @Query("SELECT * FROM transactions ORDER BY created_at DESC LIMIT :limit")
    fun getRecentFlow(limit: Int = 100): Flow<List<TransactionEntity>>

    @Query("SELECT COALESCE(MAX(card_counter), 0) FROM transactions WHERE card_uid = :cardUid")
    suspend fun getLastCounter(cardUid: String): Long
}
