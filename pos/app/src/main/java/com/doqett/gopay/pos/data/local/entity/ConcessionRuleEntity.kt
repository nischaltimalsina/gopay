package com.doqett.gopay.pos.data.local.entity

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.PrimaryKey

@Entity(
    tableName = "concession_rules",
)
data class ConcessionRuleEntity(
    @PrimaryKey
    val id: String,

    @ColumnInfo(name = "card_type_id")
    val cardTypeId: Int,

    @ColumnInfo(name = "merchant_category")
    val merchantCategory: String,

    /** "percentage" or "fixed" */
    @ColumnInfo(name = "discount_type")
    val discountType: String,

    /** Percentage (0-100) or fixed amount in paisa */
    @ColumnInfo(name = "discount_value")
    val discountValue: Int,

    /** Maximum discount in paisa (0 = no cap) */
    @ColumnInfo(name = "max_discount")
    val maxDiscount: Int = 0,

    @ColumnInfo(name = "active")
    val active: Boolean = true,

    @ColumnInfo(name = "updated_at")
    val updatedAt: Long,
)
