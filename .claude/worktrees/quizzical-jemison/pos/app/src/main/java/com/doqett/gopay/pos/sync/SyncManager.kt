package com.doqett.gopay.pos.sync

import android.content.Context
import android.util.Log
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.longPreferencesKey
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import com.doqett.gopay.pos.data.local.GoPayDatabase
import com.doqett.gopay.pos.data.local.entity.BlacklistEntity
import com.doqett.gopay.pos.data.local.entity.ConcessionRuleEntity
import com.doqett.gopay.pos.data.local.entity.TransactionEntity
import com.doqett.gopay.pos.data.remote.api.ApiClient
import com.doqett.gopay.pos.data.remote.dto.*
import com.doqett.gopay.pos.security.DeviceKeystore
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext

private val Context.syncDataStore by preferencesDataStore(name = "sync_prefs")

class SyncManager(
    private val context: Context,
    private val db: GoPayDatabase,
    private val keystore: DeviceKeystore,
) {
    companion object {
        private const val TAG = "SyncManager"
        private val KEY_TERMINAL_ID = longPreferencesKey("terminal_id")
        private val KEY_MERCHANT_ID = stringPreferencesKey("merchant_id")
        private val KEY_LAST_SYNC = longPreferencesKey("last_sync_at")
        private val KEY_BLACKLIST_VER = longPreferencesKey("blacklist_version")
        private val KEY_SERVER_URL = stringPreferencesKey("server_url")
        private val KEY_MERCHANT_CATEGORY = stringPreferencesKey("merchant_category")
    }

    // ─── Terminal Registration ───

    suspend fun registerTerminal(merchantId: String): Result<TerminalDto> = withContext(Dispatchers.IO) {
        try {
            keystore.generateDeviceKey()
            val certPem = keystore.getDeviceCertPem()
            val deviceId = keystore.getDeviceFingerprint()

            val response = ApiClient.getInstance().registerTerminal(
                RegisterTerminalRequestDto(
                    merchantId = merchantId,
                    deviceId = deviceId,
                    attestationCert = certPem,
                )
            )

            if (response.isSuccessful && response.body() != null) {
                val terminal = response.body()!!
                context.syncDataStore.edit { prefs ->
                    prefs[KEY_TERMINAL_ID] = terminal.id
                    prefs[KEY_MERCHANT_ID] = merchantId
                }
                Result.success(terminal)
            } else {
                Result.failure(Exception("Registration failed: ${response.code()} ${response.message()}"))
            }
        } catch (e: Exception) {
            Log.e(TAG, "Terminal registration failed", e)
            Result.failure(e)
        }
    }

    // ─── Transaction Sync ───

    suspend fun syncTransactions(): SyncResult = withContext(Dispatchers.IO) {
        try {
            val unsynced = db.transactionDao().getUnsynced()
            if (unsynced.isEmpty()) {
                return@withContext SyncResult(synced = 0, failed = 0, message = "Nothing to sync")
            }

            val deviceId = keystore.getDeviceFingerprint()
            val batch = unsynced.map { txn ->
                SyncTransactionDto(
                    cardUid = txn.cardUid,
                    amount = txn.amount,
                    type = txn.txnType,
                    mac = txn.mac,
                    cardCounter = txn.cardCounter,
                    timestamp = txn.createdAt,
                )
            }

            // Sign the batch payload
            val batchJson = batch.joinToString(",") { "${it.cardUid}:${it.cardCounter}" }
            val signature = android.util.Base64.encodeToString(
                keystore.sign(batchJson.toByteArray()),
                android.util.Base64.NO_WRAP
            )

            val request = SyncRequestDto(
                deviceId = deviceId,
                attestation = AttestationDto(
                    token = "",
                    timestamp = System.currentTimeMillis() / 1000,
                    appVersion = "1.0.0",
                    deviceFingerprint = deviceId,
                ),
                signature = signature,
                batch = batch,
            )

            val response = ApiClient.getInstance().syncTransactions(request)
            if (!response.isSuccessful || response.body() == null) {
                return@withContext SyncResult(
                    synced = 0,
                    failed = unsynced.size,
                    message = "Server error: ${response.code()}"
                )
            }

            val syncResp = response.body()!!
            val now = System.currentTimeMillis() / 1000

            // Mark accepted transactions
            val rejectedIndices = syncResp.errors?.map { it.index }?.toSet() ?: emptySet()
            var synced = 0
            var failed = 0

            unsynced.forEachIndexed { index, txn ->
                if (index in rejectedIndices) {
                    val error = syncResp.errors?.find { it.index == index }?.reason ?: "Unknown"
                    db.transactionDao().markRejected(txn.id, error)
                    failed++
                } else {
                    db.transactionDao().markSynced(txn.id, "${syncResp.terminalId}-$index", now)
                    synced++
                }
            }

            // Update last sync time
            context.syncDataStore.edit { prefs ->
                prefs[KEY_LAST_SYNC] = now
            }

            // Check blacklist update
            if (syncResp.blacklistVersion > getBlacklistVersion()) {
                refreshBlacklist()
            }

            SyncResult(synced = synced, failed = failed, message = "Sync complete")
        } catch (e: Exception) {
            Log.e(TAG, "Sync failed", e)
            SyncResult(synced = 0, failed = 0, message = "Sync failed: ${e.message}")
        }
    }

    // ─── Blacklist ───

    suspend fun refreshBlacklist(): Boolean = withContext(Dispatchers.IO) {
        try {
            val response = ApiClient.getInstance().getBlacklist()
            if (!response.isSuccessful || response.body() == null) return@withContext false

            val entries = response.body()!!.map { dto ->
                BlacklistEntity(
                    cardUid = dto.cardUid,
                    reason = dto.reason,
                    addedAt = System.currentTimeMillis() / 1000,
                )
            }
            db.blacklistDao().replaceAll(entries)

            // Update stored version
            val verResponse = ApiClient.getInstance().getBlacklistVersion()
            if (verResponse.isSuccessful && verResponse.body() != null) {
                context.syncDataStore.edit { prefs ->
                    prefs[KEY_BLACKLIST_VER] = verResponse.body()!!.version
                }
            }
            true
        } catch (e: Exception) {
            Log.e(TAG, "Blacklist refresh failed", e)
            false
        }
    }

    suspend fun isBlacklisted(cardUid: String): Boolean {
        return db.blacklistDao().isBlacklisted(cardUid)
    }

    // ─── Concession Rules ───

    suspend fun refreshConcessionRules(): Boolean = withContext(Dispatchers.IO) {
        try {
            val response = ApiClient.getInstance().getConcessionRules()
            if (!response.isSuccessful || response.body() == null) return@withContext false

            val rules = response.body()!!.map { dto ->
                ConcessionRuleEntity(
                    id = dto.id,
                    cardTypeId = dto.cardTypeId,
                    merchantCategory = dto.merchantCategory,
                    discountType = dto.discountType,
                    discountValue = dto.discountValue,
                    maxDiscount = dto.maxDiscount,
                    active = dto.active,
                    updatedAt = dto.updatedAt,
                )
            }
            db.concessionRuleDao().replaceAll(rules)
            true
        } catch (e: Exception) {
            Log.e(TAG, "Concession rules refresh failed", e)
            false
        }
    }

    /** Evaluate concession locally using cached rules. */
    suspend fun evaluateConcession(cardTypeId: Int, originalAmount: Int): Int {
        val category = getMerchantCategory() ?: return originalAmount
        val rule = db.concessionRuleDao().findRule(cardTypeId, category) ?: return originalAmount

        val discount = when (rule.discountType) {
            "percentage" -> {
                val raw = originalAmount * rule.discountValue / 100
                if (rule.maxDiscount > 0) minOf(raw, rule.maxDiscount) else raw
            }
            "fixed" -> minOf(rule.discountValue, originalAmount)
            else -> 0
        }
        return originalAmount - discount
    }

    // ─── Preferences ───

    suspend fun getTerminalId(): Long {
        return context.syncDataStore.data.first()[KEY_TERMINAL_ID] ?: 0L
    }

    suspend fun getMerchantId(): String? {
        return context.syncDataStore.data.first()[KEY_MERCHANT_ID]
    }

    suspend fun getLastSyncTime(): Long {
        return context.syncDataStore.data.first()[KEY_LAST_SYNC] ?: 0L
    }

    private suspend fun getBlacklistVersion(): Long {
        return context.syncDataStore.data.first()[KEY_BLACKLIST_VER] ?: 0L
    }

    suspend fun getServerUrl(): String? {
        return context.syncDataStore.data.first()[KEY_SERVER_URL]
    }

    suspend fun setServerUrl(url: String) {
        context.syncDataStore.edit { it[KEY_SERVER_URL] = url }
        ApiClient.updateBaseUrl(url)
    }

    suspend fun getMerchantCategory(): String? {
        return context.syncDataStore.data.first()[KEY_MERCHANT_CATEGORY]
    }

    suspend fun setMerchantCategory(category: String) {
        context.syncDataStore.edit { it[KEY_MERCHANT_CATEGORY] = category }
    }

    fun getUnsyncedCountFlow(): Flow<Int> = db.transactionDao().getUnsyncedCount()

    val isRegistered: Flow<Boolean> = context.syncDataStore.data.map { prefs ->
        prefs[KEY_TERMINAL_ID] != null && prefs[KEY_TERMINAL_ID] != 0L
    }
}

data class SyncResult(
    val synced: Int,
    val failed: Int,
    val message: String,
)
