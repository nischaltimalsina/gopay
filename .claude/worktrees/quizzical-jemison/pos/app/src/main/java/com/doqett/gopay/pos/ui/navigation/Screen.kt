package com.doqett.gopay.pos.ui.navigation

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.History
import androidx.compose.material.icons.filled.Payment
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Sync
import androidx.compose.material.icons.filled.AddCard
import androidx.compose.ui.graphics.vector.ImageVector

sealed class Screen(
    val route: String,
    val title: String,
    val icon: ImageVector,
) {
    data object Payment : Screen("payment", "Payment", Icons.Default.Payment)
    data object TopUp : Screen("topup", "Top Up", Icons.Default.AddCard)
    data object History : Screen("history", "History", Icons.Default.History)
    data object Sync : Screen("sync", "Sync", Icons.Default.Sync)
    data object Settings : Screen("settings", "Settings", Icons.Default.Settings)

    companion object {
        val bottomBarItems = listOf(Payment, TopUp, History, Sync, Settings)
    }
}
