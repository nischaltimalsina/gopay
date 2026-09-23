package com.doqett.gopay.pos.ui.components

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.doqett.gopay.pos.nfc.CardMetadata
import com.doqett.gopay.pos.nfc.DESFireConstants

@Composable
fun CardInfoCard(
    metadata: CardMetadata,
    balance: Int,
    modifier: Modifier = Modifier,
) {
    Card(
        modifier = modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.primaryContainer,
        ),
    ) {
        Column(
            modifier = Modifier.padding(20.dp),
        ) {
            Text(
                text = metadata.cardTypeName,
                style = MaterialTheme.typography.labelLarge,
                color = MaterialTheme.colorScheme.onPrimaryContainer,
            )
            Spacer(modifier = Modifier.height(4.dp))
            Text(
                text = metadata.uidHex,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f),
            )
            Spacer(modifier = Modifier.height(16.dp))
            Text(
                text = formatPaisa(balance),
                style = MaterialTheme.typography.displayLarge,
                color = MaterialTheme.colorScheme.onPrimaryContainer,
                fontWeight = FontWeight.Bold,
            )
            Text(
                text = "Balance",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f),
            )
        }
    }
}

@Composable
fun AmountDisplay(
    amount: Int,
    label: String,
    modifier: Modifier = Modifier,
    isNegative: Boolean = false,
) {
    Column(
        modifier = modifier,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(
            text = if (isNegative) "-${formatPaisa(amount)}" else formatPaisa(amount),
            style = MaterialTheme.typography.headlineLarge,
            color = if (isNegative) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary,
            fontWeight = FontWeight.Bold,
        )
        Text(
            text = label,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
fun TransactionRow(
    type: Int,
    amount: Int,
    cardUid: String,
    timestamp: Long,
    modifier: Modifier = Modifier,
) {
    val isCredit = amount > 0
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(vertical = 12.dp, horizontal = 16.dp),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = txnTypeName(type),
                style = MaterialTheme.typography.titleMedium,
            )
            Text(
                text = cardUid.take(14) + "…",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Text(
            text = if (isCredit) "+${formatPaisa(amount)}" else formatPaisa(amount),
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.SemiBold,
            color = if (isCredit) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error,
        )
    }
}

@Composable
fun NFCPromptDialog(
    title: String = "Tap Card",
    message: String = "Hold the NFC card against the back of the device",
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                CircularProgressIndicator(
                    modifier = Modifier.padding(16.dp),
                    color = MaterialTheme.colorScheme.primary,
                )
                Text(
                    text = message,
                    textAlign = TextAlign.Center,
                )
            }
        },
        confirmButton = {
            TextButton(onClick = onDismiss) {
                Text("Cancel")
            }
        },
    )
}

@Composable
fun StatusChip(
    label: String,
    isPositive: Boolean,
    modifier: Modifier = Modifier,
) {
    Surface(
        modifier = modifier,
        shape = MaterialTheme.shapes.small,
        color = if (isPositive) {
            MaterialTheme.colorScheme.primary.copy(alpha = 0.12f)
        } else {
            MaterialTheme.colorScheme.error.copy(alpha = 0.12f)
        },
    ) {
        Text(
            text = label,
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
            style = MaterialTheme.typography.labelMedium,
            color = if (isPositive) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error,
        )
    }
}

/** Format paisa amount as NPR string: 100000 → "Rs. 1,000.00" */
fun formatPaisa(paisa: Int): String {
    val abs = kotlin.math.abs(paisa)
    val rupees = abs / 100
    val paise = abs % 100
    val sign = if (paisa < 0) "-" else ""

    // Nepali grouping: last 3 digits, then groups of 2
    val rupeeStr = rupees.toString()
    val formatted = if (rupeeStr.length <= 3) {
        rupeeStr
    } else {
        val last3 = rupeeStr.takeLast(3)
        val rest = rupeeStr.dropLast(3)
        val grouped = rest.reversed().chunked(2).joinToString(",").reversed()
        "$grouped,$last3"
    }
    return "${sign}Rs. $formatted.${"%02d".format(paise)}"
}

private fun txnTypeName(type: Int): String = when (type) {
    DESFireConstants.TXN_TYPE_PURCHASE -> "Purchase"
    DESFireConstants.TXN_TYPE_TOPUP -> "Top Up"
    DESFireConstants.TXN_TYPE_REFUND -> "Refund"
    DESFireConstants.TXN_TYPE_CORRECTION -> "Correction"
    else -> "Unknown"
}
