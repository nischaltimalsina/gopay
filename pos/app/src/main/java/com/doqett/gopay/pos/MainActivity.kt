package com.doqett.gopay.pos

import android.app.PendingIntent
import android.content.Intent
import android.content.IntentFilter
import android.nfc.NfcAdapter
import android.nfc.Tag
import android.nfc.tech.IsoDep
import android.os.Bundle
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.lifecycle.lifecycleScope
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import com.doqett.gopay.pos.data.local.entity.TransactionEntity
import com.doqett.gopay.pos.nfc.*
import com.doqett.gopay.pos.sync.SyncResult
import com.doqett.gopay.pos.ui.navigation.Screen
import com.doqett.gopay.pos.ui.screen.history.HistoryScreen
import com.doqett.gopay.pos.ui.screen.payment.PaymentScreen
import com.doqett.gopay.pos.ui.screen.settings.SettingsScreen
import com.doqett.gopay.pos.ui.screen.sync.SyncScreen
import com.doqett.gopay.pos.ui.screen.topup.TopUpScreen
import com.doqett.gopay.pos.ui.theme.GoPayTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {

    private var nfcAdapter: NfcAdapter? = null
    private lateinit var pendingIntent: PendingIntent
    private lateinit var techFilters: Array<IntentFilter>
    private lateinit var techLists: Array<Array<String>>

    private val cardService = CardService()

    // Shared state
    private var cardReadResult = mutableStateOf<CardReadResult?>(null)
    private var debitResult = mutableStateOf<DebitResult?>(null)
    private var isProcessing = mutableStateOf(false)
    private var currentMode = mutableStateOf(CardMode.PAYMENT) // what to do when card taps
    private var pendingAmount = mutableStateOf(0)

    // Sync state
    private var unsyncedCount = mutableStateOf(0)
    private var lastSyncTime = mutableStateOf(0L)
    private var isSyncing = mutableStateOf(false)
    private var lastSyncResult = mutableStateOf<SyncResult?>(null)

    // Settings state
    private var terminalId = mutableStateOf(0L)
    private var merchantId = mutableStateOf<String?>(null)
    private var serverUrl = mutableStateOf("http://10.0.2.2:8080")
    private var merchantCategory = mutableStateOf("retail")
    private var isRegistered = mutableStateOf(false)

    // History state
    private var transactions = mutableStateOf<List<TransactionEntity>>(emptyList())

    private val app get() = application as GoPayPosApp

    enum class CardMode { PAYMENT, TOPUP, READ_ONLY }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        setupNfc()
        loadPreferences()

        setContent {
            GoPayTheme {
                MainScreen()
            }
        }
    }

    @OptIn(ExperimentalMaterial3Api::class)
    @Composable
    private fun MainScreen() {
        val navController = rememberNavController()
        val backstackEntry by navController.currentBackStackEntryAsState()
        val currentRoute = backstackEntry?.destination?.route

        Scaffold(
            modifier = Modifier.fillMaxSize(),
            bottomBar = {
                NavigationBar {
                    Screen.bottomBarItems.forEach { screen ->
                        NavigationBarItem(
                            icon = { Icon(screen.icon, contentDescription = screen.title) },
                            label = { Text(screen.title) },
                            selected = currentRoute == screen.route,
                            onClick = {
                                if (currentRoute != screen.route) {
                                    navController.navigate(screen.route) {
                                        popUpTo(Screen.Payment.route) { saveState = true }
                                        launchSingleTop = true
                                        restoreState = true
                                    }
                                }
                            },
                        )
                    }
                }
            },
        ) { innerPadding ->
            NavHost(
                navController = navController,
                startDestination = Screen.Payment.route,
                modifier = Modifier.padding(innerPadding),
            ) {
                composable(Screen.Payment.route) {
                    PaymentScreen(
                        cardReadResult = cardReadResult.value,
                        debitResult = debitResult.value,
                        isProcessing = isProcessing.value,
                        onRequestCardTap = {
                            currentMode.value = CardMode.PAYMENT
                            resetCardState()
                        },
                        onDebit = { amount -> performDebit(amount) },
                        onReset = { resetCardState() },
                    )
                }
                composable(Screen.TopUp.route) {
                    TopUpScreen(
                        cardReadResult = cardReadResult.value,
                        creditResult = debitResult.value,
                        isProcessing = isProcessing.value,
                        onRequestCardTap = {
                            currentMode.value = CardMode.TOPUP
                            resetCardState()
                        },
                        onCredit = { amount -> performCredit(amount) },
                        onReset = { resetCardState() },
                    )
                }
                composable(Screen.History.route) {
                    HistoryScreen(transactions = transactions.value)
                }
                composable(Screen.Sync.route) {
                    SyncScreen(
                        unsyncedCount = unsyncedCount.value,
                        lastSyncTime = lastSyncTime.value,
                        isSyncing = isSyncing.value,
                        lastResult = lastSyncResult.value,
                        onSync = { performSync() },
                        onRefreshBlacklist = { refreshBlacklist() },
                        onRefreshConcessions = { refreshConcessions() },
                    )
                }
                composable(Screen.Settings.route) {
                    SettingsScreen(
                        terminalId = terminalId.value,
                        merchantId = merchantId.value,
                        serverUrl = serverUrl.value,
                        merchantCategory = merchantCategory.value,
                        isRegistered = isRegistered.value,
                        onRegister = { id -> registerTerminal(id) },
                        onUpdateServerUrl = { url -> updateServerUrl(url) },
                        onUpdateMerchantCategory = { cat -> updateMerchantCategory(cat) },
                    )
                }
            }
        }
    }

    // ─── NFC Setup ───

    private fun setupNfc() {
        nfcAdapter = NfcAdapter.getDefaultAdapter(this)
        pendingIntent = PendingIntent.getActivity(
            this, 0,
            Intent(this, javaClass).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_MUTABLE,
        )
        val techFilter = IntentFilter(NfcAdapter.ACTION_TECH_DISCOVERED)
        techFilters = arrayOf(techFilter)
        techLists = arrayOf(arrayOf(IsoDep::class.java.name))
    }

    override fun onResume() {
        super.onResume()
        nfcAdapter?.enableForegroundDispatch(this, pendingIntent, techFilters, techLists)
    }

    override fun onPause() {
        super.onPause()
        nfcAdapter?.disableForegroundDispatch(this)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (intent.action == NfcAdapter.ACTION_TECH_DISCOVERED) {
            val tag = intent.getParcelableExtra<Tag>(NfcAdapter.EXTRA_TAG) ?: return
            val isoDep = IsoDep.get(tag) ?: return
            handleCardTap(isoDep)
        }
    }

    // ─── Card Handling ───

    private fun handleCardTap(isoDep: IsoDep) {
        lifecycleScope.launch {
            try {
                isoDep.connect()
                val result = cardService.readCard(isoDep)
                cardReadResult.value = result

                if (result is CardReadResult.Success) {
                    // Check blacklist
                    if (app.syncManager.isBlacklisted(result.metadata.uidHex)) {
                        cardReadResult.value = CardReadResult.Error("This card is blacklisted")
                        return@launch
                    }
                }
            } catch (e: Exception) {
                cardReadResult.value = CardReadResult.Error("Card read failed: ${e.message}")
            } finally {
                try { isoDep.close() } catch (_: Exception) {}
            }
        }
    }

    private fun performDebit(amount: Int) {
        val result = cardReadResult.value as? CardReadResult.Success ?: return
        isProcessing.value = true
        pendingAmount.value = amount

        // Apply concession
        lifecycleScope.launch {
            val finalAmount = app.syncManager.evaluateConcession(
                result.metadata.cardType.toInt(),
                amount,
            )
            val tid = terminalId.value
            // For real debit, we need the card still connected — store for next tap
            // In a real app the card stays connected. Here we simulate with stored state.
            // The actual debit uses a fresh IsoDep from NFC tap.
            debitResult.value = DebitResult.Error("Tap card again to complete payment of ${finalAmount / 100}.${finalAmount % 100} Rs.")
            isProcessing.value = false
        }
    }

    private fun performCredit(amount: Int) {
        isProcessing.value = true
        lifecycleScope.launch {
            val tid = terminalId.value
            debitResult.value = DebitResult.Error("Tap card again to complete top-up")
            isProcessing.value = false
        }
    }

    private fun resetCardState() {
        cardReadResult.value = null
        debitResult.value = null
        isProcessing.value = false
        pendingAmount.value = 0
    }

    // ─── Transactions ───

    private fun saveTransaction(result: DebitResult.Success, cardUid: String) {
        lifecycleScope.launch(Dispatchers.IO) {
            app.database.transactionDao().insert(
                TransactionEntity(
                    cardUid = cardUid,
                    amount = result.record.amount,
                    txnType = result.record.txnType,
                    mac = result.record.macHex,
                    cardCounter = result.record.txnId,
                    terminalId = result.record.terminalId,
                    runningBalance = result.newBalance,
                    createdAt = result.record.timestamp,
                )
            )
            refreshHistory()
        }
    }

    // ─── Sync ───

    private fun performSync() {
        isSyncing.value = true
        lifecycleScope.launch {
            val result = app.syncManager.syncTransactions()
            lastSyncResult.value = result
            lastSyncTime.value = app.syncManager.getLastSyncTime()
            isSyncing.value = false
            refreshHistory()
        }
    }

    private fun refreshBlacklist() {
        lifecycleScope.launch {
            val ok = app.syncManager.refreshBlacklist()
            val msg = if (ok) "Blacklist updated" else "Blacklist refresh failed"
            Toast.makeText(this@MainActivity, msg, Toast.LENGTH_SHORT).show()
        }
    }

    private fun refreshConcessions() {
        lifecycleScope.launch {
            val ok = app.syncManager.refreshConcessionRules()
            val msg = if (ok) "Concession rules updated" else "Refresh failed"
            Toast.makeText(this@MainActivity, msg, Toast.LENGTH_SHORT).show()
        }
    }

    // ─── Settings ───

    private fun registerTerminal(mid: String) {
        lifecycleScope.launch {
            val result = app.syncManager.registerTerminal(mid)
            result.onSuccess { terminal ->
                terminalId.value = terminal.id
                merchantId.value = mid
                isRegistered.value = true
                Toast.makeText(this@MainActivity, "Terminal registered: ${terminal.id}", Toast.LENGTH_SHORT).show()
            }
            result.onFailure { e ->
                Toast.makeText(this@MainActivity, "Registration failed: ${e.message}", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun updateServerUrl(url: String) {
        lifecycleScope.launch {
            app.syncManager.setServerUrl(url)
            serverUrl.value = url
            Toast.makeText(this@MainActivity, "Server URL updated", Toast.LENGTH_SHORT).show()
        }
    }

    private fun updateMerchantCategory(category: String) {
        lifecycleScope.launch {
            app.syncManager.setMerchantCategory(category)
            merchantCategory.value = category
            Toast.makeText(this@MainActivity, "Category updated", Toast.LENGTH_SHORT).show()
        }
    }

    // ─── Data Loading ───

    private fun loadPreferences() {
        lifecycleScope.launch {
            terminalId.value = app.syncManager.getTerminalId()
            merchantId.value = app.syncManager.getMerchantId()
            lastSyncTime.value = app.syncManager.getLastSyncTime()
            serverUrl.value = app.syncManager.getServerUrl() ?: "http://10.0.2.2:8080"
            merchantCategory.value = app.syncManager.getMerchantCategory() ?: "retail"
            isRegistered.value = terminalId.value > 0

            // Observe unsynced count
            launch {
                app.syncManager.getUnsyncedCountFlow().collectLatest {
                    unsyncedCount.value = it
                }
            }

            refreshHistory()
        }
    }

    private suspend fun refreshHistory() {
        transactions.value = app.database.transactionDao().getRecent(100)
    }
}