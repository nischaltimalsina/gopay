package com.doqett.gopay.pos.data.local.dao

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.Transaction
import com.doqett.gopay.pos.data.local.entity.ConcessionRuleEntity

@Dao
interface ConcessionRuleDao {

    @Query(
        """
        SELECT * FROM concession_rules
        WHERE card_type_id = :cardTypeId
        AND merchant_category = :merchantCategory
        AND active = 1
        LIMIT 1
        """
    )
    suspend fun findRule(cardTypeId: Int, merchantCategory: String): ConcessionRuleEntity?

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertAll(rules: List<ConcessionRuleEntity>)

    @Transaction
    suspend fun replaceAll(rules: List<ConcessionRuleEntity>) {
        deleteAll()
        insertAll(rules)
    }

    @Query("DELETE FROM concession_rules")
    suspend fun deleteAll()

    @Query("SELECT COUNT(*) FROM concession_rules WHERE active = 1")
    suspend fun activeCount(): Int
}
