package com.doqett.gopay.pos.data.local

import android.content.Context
import androidx.room.Database
import androidx.room.Room
import androidx.room.RoomDatabase
import com.doqett.gopay.pos.data.local.dao.BlacklistDao
import com.doqett.gopay.pos.data.local.dao.ConcessionRuleDao
import com.doqett.gopay.pos.data.local.dao.TransactionDao
import com.doqett.gopay.pos.data.local.entity.BlacklistEntity
import com.doqett.gopay.pos.data.local.entity.ConcessionRuleEntity
import com.doqett.gopay.pos.data.local.entity.TransactionEntity

@Database(
    entities = [
        TransactionEntity::class,
        BlacklistEntity::class,
        ConcessionRuleEntity::class,
    ],
    version = 1,
    exportSchema = false,
)
abstract class GoPayDatabase : RoomDatabase() {

    abstract fun transactionDao(): TransactionDao
    abstract fun blacklistDao(): BlacklistDao
    abstract fun concessionRuleDao(): ConcessionRuleDao

    companion object {
        @Volatile
        private var INSTANCE: GoPayDatabase? = null

        fun getInstance(context: Context): GoPayDatabase {
            return INSTANCE ?: synchronized(this) {
                INSTANCE ?: Room.databaseBuilder(
                    context.applicationContext,
                    GoPayDatabase::class.java,
                    "gopay_pos.db"
                )
                    .fallbackToDestructiveMigration()
                    .build()
                    .also { INSTANCE = it }
            }
        }
    }
}
