package com.doqett.gopay.pos.ui.screen.history

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.doqett.gopay.pos.data.local.entity.TransactionEntity
import com.doqett.gopay.pos.ui.components.StatusChip
import com.doqett.gopay.pos.ui.components.TransactionRow

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HistoryScreen(
    transactions: List<TransactionEntity>,
) {
    Column(modifier = Modifier.fillMaxSize()) {
        if (transactions.isEmpty()) {
            Box(
                modifier = Modifier.fillMaxSize(),
                contentAlignment = Alignment.Center,
            ) {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(
                        text = "No transactions yet",
                        style = MaterialTheme.typography.titleLarge,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Spacer(modifier = Modifier.height(8.dp))
                    Text(
                        text = "Process a payment to see it here",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        } else {
            LazyColumn(
                modifier = Modifier.fillMaxSize(),
            ) {
                items(transactions, key = { it.id }) { txn ->
                    Column {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(horizontal = 16.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            TransactionRow(
                                type = txn.txnType,
                                amount = txn.amount,
                                cardUid = txn.cardUid,
                                timestamp = txn.createdAt,
                                modifier = Modifier.weight(1f),
                            )
                            StatusChip(
                                label = when (txn.syncStatus) {
                                    TransactionEntity.SYNC_SYNCED -> "Synced"
                                    TransactionEntity.SYNC_REJECTED -> "Rejected"
                                    else -> "Pending"
                                },
                                isPositive = txn.syncStatus == TransactionEntity.SYNC_SYNCED,
                            )
                        }
                        HorizontalDivider(
                            modifier = Modifier.padding(horizontal = 16.dp),
                            color = MaterialTheme.colorScheme.surfaceVariant,
                        )
                    }
                }
            }
        }
    }
}
