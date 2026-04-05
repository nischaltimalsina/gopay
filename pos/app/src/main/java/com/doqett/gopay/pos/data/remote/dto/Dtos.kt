package com.doqett.gopay.pos.data.remote.dto

import com.squareup.moshi.Json
import com.squareup.moshi.JsonClass

// ─── Sync ───

@JsonClass(generateAdapter = true)
data class SyncRequestDto(
    @Json(name = "device_id") val deviceId: String,
    @Json(name = "attestation") val attestation: AttestationDto,
    @Json(name = "signature") val signature: String,
    @Json(name = "batch") val batch: List<SyncTransactionDto>,
)

@JsonClass(generateAdapter = true)
data class AttestationDto(
    @Json(name = "token") val token: String,
    @Json(name = "timestamp") val timestamp: Long,
    @Json(name = "app_version") val appVersion: String,
    @Json(name = "device_fingerprint") val deviceFingerprint: String,
)

@JsonClass(generateAdapter = true)
data class SyncTransactionDto(
    @Json(name = "card_uid") val cardUid: String,
    @Json(name = "amount") val amount: Int,
    @Json(name = "type") val type: Int,
    @Json(name = "mac") val mac: String,
    @Json(name = "card_counter") val cardCounter: Long,
    @Json(name = "timestamp") val timestamp: Long,
)

@JsonClass(generateAdapter = true)
data class SyncResponseDto(
    @Json(name = "accepted") val accepted: Int,
    @Json(name = "rejected") val rejected: Int,
    @Json(name = "duplicates") val duplicates: Int,
    @Json(name = "errors") val errors: List<SyncErrorDto>?,
    @Json(name = "server_time") val serverTime: Long,
    @Json(name = "terminal_id") val terminalId: Long,
    @Json(name = "blacklist_version") val blacklistVersion: Long,
)

@JsonClass(generateAdapter = true)
data class SyncErrorDto(
    @Json(name = "index") val index: Int,
    @Json(name = "card_uid") val cardUid: String,
    @Json(name = "counter") val counter: Long,
    @Json(name = "reason") val reason: String,
)

// ─── Terminal ───

@JsonClass(generateAdapter = true)
data class RegisterTerminalRequestDto(
    @Json(name = "merchant_id") val merchantId: String,
    @Json(name = "device_id") val deviceId: String,
    @Json(name = "attestation_cert") val attestationCert: String,
)

@JsonClass(generateAdapter = true)
data class TerminalDto(
    @Json(name = "id") val id: Long,
    @Json(name = "merchant_id") val merchantId: String,
    @Json(name = "device_id") val deviceId: String,
    @Json(name = "status") val status: String,
    @Json(name = "last_sync_at") val lastSyncAt: String?,
)

// ─── Blacklist ───

@JsonClass(generateAdapter = true)
data class BlacklistVersionDto(
    @Json(name = "version") val version: Long,
    @Json(name = "count") val count: Int,
    @Json(name = "updated_at") val updatedAt: String,
)

@JsonClass(generateAdapter = true)
data class BlacklistEntryDto(
    @Json(name = "card_uid") val cardUid: String,
    @Json(name = "reason") val reason: String?,
)

// ─── Concession ───

@JsonClass(generateAdapter = true)
data class ConcessionEvalRequestDto(
    @Json(name = "card_type_id") val cardTypeId: Int,
    @Json(name = "merchant_category") val merchantCategory: String,
    @Json(name = "original_amount") val originalAmount: Int,
)

@JsonClass(generateAdapter = true)
data class ConcessionEvalResultDto(
    @Json(name = "rule_id") val ruleId: String?,
    @Json(name = "discount_type") val discountType: String?,
    @Json(name = "discount_value") val discountValue: Int,
    @Json(name = "discount_amount") val discountAmount: Int,
    @Json(name = "final_amount") val finalAmount: Int,
    @Json(name = "applied") val applied: Boolean,
)

@JsonClass(generateAdapter = true)
data class ConcessionRuleDto(
    @Json(name = "id") val id: String,
    @Json(name = "card_type_id") val cardTypeId: Int,
    @Json(name = "merchant_category") val merchantCategory: String,
    @Json(name = "discount_type") val discountType: String,
    @Json(name = "discount_value") val discountValue: Int,
    @Json(name = "max_discount") val maxDiscount: Int,
    @Json(name = "active") val active: Boolean,
    @Json(name = "updated_at") val updatedAt: Long,
)

// ─── Top-up ───

@JsonClass(generateAdapter = true)
data class TopUpRequestDto(
    @Json(name = "card_uid") val cardUid: String,
    @Json(name = "amount") val amount: Int,
    @Json(name = "terminal_id") val terminalId: Long,
    @Json(name = "mac") val mac: String,
    @Json(name = "card_counter") val cardCounter: Long,
)

@JsonClass(generateAdapter = true)
data class TopUpResponseDto(
    @Json(name = "transaction_id") val transactionId: String,
    @Json(name = "new_balance") val newBalance: Int,
)

// ─── Card Types ───

@JsonClass(generateAdapter = true)
data class CardTypeDto(
    @Json(name = "id") val id: Int,
    @Json(name = "name") val name: String,
    @Json(name = "max_balance") val maxBalance: Int,
    @Json(name = "daily_limit") val dailyLimit: Int,
)

// ─── Generic wrapper ───

@JsonClass(generateAdapter = true)
data class ApiResponse<T>(
    @Json(name = "data") val data: T?,
    @Json(name = "error") val error: String?,
    @Json(name = "message") val message: String?,
)
