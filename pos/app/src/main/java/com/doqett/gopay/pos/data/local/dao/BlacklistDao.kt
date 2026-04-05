package com.doqett.gopay.pos.data.local.dao

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.Transaction
import com.doqett.gopay.pos.data.local.entity.BlacklistEntity

@Dao
interface BlacklistDao {

    @Query("SELECT EXISTS(SELECT 1 FROM blacklist WHERE card_uid = :cardUid)")
    suspend fun isBlacklisted(cardUid: String): Boolean

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertAll(entries: List<BlacklistEntity>)

    @Transaction
    suspend fun replaceAll(entries: List<BlacklistEntity>) {
        deleteAll()
        insertAll(entries)
    }

    @Query("DELETE FROM blacklist")
    suspend fun deleteAll()

    @Query("SELECT COUNT(*) FROM blacklist")
    suspend fun count(): Int
}
