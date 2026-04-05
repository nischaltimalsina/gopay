package com.doqett.gopay.pos.ui.screen.sync

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.doqett.gopay.pos.sync.SyncResult
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

@Composable
fun SyncScreen(
    unsyncedCount: Int,
    lastSyncTime: Long,
    isSyncing: Boolean,
    lastResult: SyncResult?,
    onSync: () -> Unit,
    onRefreshBlacklist: () -> Unit,
    onRefreshConcessions: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(
            text = "Sync Status",
            style = MaterialTheme.typography.headlineMedium,
        )
        Spacer(modifier = Modifier.height(32.dp))

        // Unsynced count
        Card(
            modifier = Modifier.fillMaxWidth(),
            colors = CardDefaults.cardColors(
                containerColor = if (unsyncedCount > 0) {
                    MaterialTheme.colorScheme.tertiary.copy(alpha = 0.12f)
                } else {
                    MaterialTheme.colorScheme.primary.copy(alpha = 0.12f)
                },
            ),
        ) {
            Column(
                modifier = Modifier.padding(20.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text(
                    text = unsyncedCount.toString(),
                    style = MaterialTheme.typography.displayLarge,
                    fontWeight = FontWeight.Bold,
                    color = if (unsyncedCount > 0) {
                        MaterialTheme.colorScheme.tertiary
                    } else {
                        MaterialTheme.colorScheme.primary
                    },
                )
                Text(
                    text = "Transactions pending sync",
                    style = MaterialTheme.typography.bodyLarge,
                )
            }
        }

        Spacer(modifier = Modifier.height(16.dp))

        // Last sync time
        if (lastSyncTime > 0) {
            val dateFormat = SimpleDateFormat("MMM dd, yyyy HH:mm", Locale.getDefault())
            Text(
                text = "Last sync: ${dateFormat.format(Date(lastSyncTime * 1000))}",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        } else {
            Text(
                text = "Never synced",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }

        Spacer(modifier = Modifier.height(24.dp))

        // Sync button
        Button(
            onClick = onSync,
            modifier = Modifier
                .fillMaxWidth()
                .height(56.dp),
            enabled = !isSyncing && unsyncedCount > 0,
        ) {
            if (isSyncing) {
                CircularProgressIndicator(
                    modifier = Modifier.size(24.dp),
                    color = MaterialTheme.colorScheme.onPrimary,
                    strokeWidth = 2.dp,
                )
                Spacer(modifier = Modifier.width(12.dp))
                Text("Syncing…")
            } else {
                Text("Sync Now")
            }
        }

        // Last result
        lastResult?.let { result ->
            Spacer(modifier = Modifier.height(16.dp))
            Card(
                modifier = Modifier.fillMaxWidth(),
                colors = CardDefaults.cardColors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                ),
            ) {
                Column(modifier = Modifier.padding(16.dp)) {
                    Text(result.message, style = MaterialTheme.typography.titleMedium)
                    if (result.synced > 0 || result.failed > 0) {
                        Spacer(modifier = Modifier.height(8.dp))
                        Text("Synced: ${result.synced}", style = MaterialTheme.typography.bodyMedium)
                        Text("Failed: ${result.failed}", style = MaterialTheme.typography.bodyMedium)
                    }
                }
            }
        }

        Spacer(modifier = Modifier.height(32.dp))
        HorizontalDivider()
        Spacer(modifier = Modifier.height(16.dp))

        // Data refresh buttons
        Text(
            text = "Data Updates",
            style = MaterialTheme.typography.titleMedium,
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(modifier = Modifier.height(12.dp))

        OutlinedButton(
            onClick = onRefreshBlacklist,
            modifier = Modifier.fillMaxWidth().height(48.dp),
            enabled = !isSyncing,
        ) {
            Text("Refresh Blacklist")
        }
        Spacer(modifier = Modifier.height(8.dp))
        OutlinedButton(
            onClick = onRefreshConcessions,
            modifier = Modifier.fillMaxWidth().height(48.dp),
            enabled = !isSyncing,
        ) {
            Text("Refresh Concession Rules")
        }
    }
}
