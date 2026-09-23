package com.doqett.gopay.pos.ui.screen.payment

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.doqett.gopay.pos.nfc.CardReadResult
import com.doqett.gopay.pos.nfc.DebitResult
import com.doqett.gopay.pos.ui.components.CardInfoCard
import com.doqett.gopay.pos.ui.components.NFCPromptDialog
import com.doqett.gopay.pos.ui.components.formatPaisa

enum class PaymentStep {
    ENTER_AMOUNT,
    WAITING_FOR_CARD,
    CARD_READ,
    PROCESSING,
    RESULT,
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PaymentScreen(
    cardReadResult: CardReadResult?,
    debitResult: DebitResult?,
    isProcessing: Boolean,
    onRequestCardTap: () -> Unit,
    onDebit: (amount: Int) -> Unit,
    onReset: () -> Unit,
) {
    var amountText by remember { mutableStateOf("") }
    var step by remember { mutableStateOf(PaymentStep.ENTER_AMOUNT) }

    // React to card read
    LaunchedEffect(cardReadResult) {
        if (cardReadResult is CardReadResult.Success && step == PaymentStep.WAITING_FOR_CARD) {
            step = PaymentStep.CARD_READ
        }
    }

    // React to debit result
    LaunchedEffect(debitResult) {
        if (debitResult != null && step == PaymentStep.PROCESSING) {
            step = PaymentStep.RESULT
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        when (step) {
            PaymentStep.ENTER_AMOUNT -> {
                Spacer(modifier = Modifier.height(48.dp))
                Text(
                    text = "Enter Amount",
                    style = MaterialTheme.typography.headlineMedium,
                )
                Spacer(modifier = Modifier.height(32.dp))

                OutlinedTextField(
                    value = amountText,
                    onValueChange = { value ->
                        if (value.all { it.isDigit() || it == '.' }) {
                            amountText = value
                        }
                    },
                    label = { Text("Amount (Rs.)") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier.fillMaxWidth(),
                    textStyle = MaterialTheme.typography.headlineLarge.copy(
                        textAlign = TextAlign.Center,
                    ),
                    singleLine = true,
                )

                Spacer(modifier = Modifier.height(8.dp))

                val amountPaisa = amountToPaisa(amountText)
                if (amountPaisa > 0) {
                    Text(
                        text = formatPaisa(amountPaisa),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }

                Spacer(modifier = Modifier.weight(1f))

                Button(
                    onClick = {
                        step = PaymentStep.WAITING_FOR_CARD
                        onRequestCardTap()
                    },
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(56.dp),
                    enabled = amountPaisa > 0,
                ) {
                    Text("Charge ${if (amountPaisa > 0) formatPaisa(amountPaisa) else ""}")
                }
            }

            PaymentStep.WAITING_FOR_CARD -> {
                NFCPromptDialog(
                    title = "Tap Card to Charge",
                    message = "Hold the customer's card against the back of the device\n\nAmount: ${formatPaisa(amountToPaisa(amountText))}",
                    onDismiss = {
                        step = PaymentStep.ENTER_AMOUNT
                    },
                )
            }

            PaymentStep.CARD_READ -> {
                val result = cardReadResult as? CardReadResult.Success
                if (result != null) {
                    Spacer(modifier = Modifier.height(24.dp))
                    CardInfoCard(metadata = result.metadata, balance = result.balance)
                    Spacer(modifier = Modifier.height(24.dp))

                    val amountPaisa = amountToPaisa(amountText)
                    Card(
                        modifier = Modifier.fillMaxWidth(),
                        colors = CardDefaults.cardColors(
                            containerColor = MaterialTheme.colorScheme.surfaceVariant,
                        ),
                    ) {
                        Column(
                            modifier = Modifier.padding(20.dp),
                            horizontalAlignment = Alignment.CenterHorizontally,
                        ) {
                            Text("Charge Amount", style = MaterialTheme.typography.labelLarge)
                            Text(
                                text = formatPaisa(amountPaisa),
                                style = MaterialTheme.typography.headlineLarge,
                                fontWeight = FontWeight.Bold,
                                color = MaterialTheme.colorScheme.error,
                            )
                            Spacer(modifier = Modifier.height(8.dp))
                            Text(
                                text = "New balance: ${formatPaisa(result.balance - amountPaisa)}",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }

                    Spacer(modifier = Modifier.weight(1f))

                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(12.dp),
                    ) {
                        OutlinedButton(
                            onClick = {
                                step = PaymentStep.ENTER_AMOUNT
                                onReset()
                            },
                            modifier = Modifier.weight(1f).height(56.dp),
                        ) {
                            Text("Cancel")
                        }
                        Button(
                            onClick = {
                                step = PaymentStep.PROCESSING
                                onDebit(amountPaisa)
                            },
                            modifier = Modifier.weight(1f).height(56.dp),
                            enabled = result.balance >= amountPaisa,
                        ) {
                            Text("Confirm")
                        }
                    }
                }
            }

            PaymentStep.PROCESSING -> {
                Spacer(modifier = Modifier.weight(1f))
                CircularProgressIndicator(modifier = Modifier.size(64.dp))
                Spacer(modifier = Modifier.height(16.dp))
                Text("Processing payment…", style = MaterialTheme.typography.titleLarge)
                Spacer(modifier = Modifier.weight(1f))
            }

            PaymentStep.RESULT -> {
                Spacer(modifier = Modifier.height(48.dp))
                when (val result = debitResult) {
                    is DebitResult.Success -> {
                        Text(
                            text = "✓",
                            style = MaterialTheme.typography.displayLarge,
                            color = MaterialTheme.colorScheme.primary,
                        )
                        Spacer(modifier = Modifier.height(16.dp))
                        Text(
                            text = "Payment Successful",
                            style = MaterialTheme.typography.headlineMedium,
                            color = MaterialTheme.colorScheme.primary,
                        )
                        Spacer(modifier = Modifier.height(24.dp))
                        Text(
                            text = formatPaisa(-result.record.amount),
                            style = MaterialTheme.typography.headlineLarge,
                            fontWeight = FontWeight.Bold,
                        )
                        Spacer(modifier = Modifier.height(8.dp))
                        Text(
                            text = "New balance: ${formatPaisa(result.newBalance)}",
                            style = MaterialTheme.typography.bodyLarge,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    is DebitResult.InsufficientBalance -> {
                        Text(
                            text = "✕",
                            style = MaterialTheme.typography.displayLarge,
                            color = MaterialTheme.colorScheme.error,
                        )
                        Spacer(modifier = Modifier.height(16.dp))
                        Text(
                            text = "Insufficient Balance",
                            style = MaterialTheme.typography.headlineMedium,
                            color = MaterialTheme.colorScheme.error,
                        )
                        Spacer(modifier = Modifier.height(8.dp))
                        Text(
                            text = "Card balance: ${formatPaisa(result.currentBalance)}",
                            style = MaterialTheme.typography.bodyLarge,
                        )
                    }
                    is DebitResult.Error -> {
                        Text(
                            text = "✕",
                            style = MaterialTheme.typography.displayLarge,
                            color = MaterialTheme.colorScheme.error,
                        )
                        Spacer(modifier = Modifier.height(16.dp))
                        Text(
                            text = "Payment Failed",
                            style = MaterialTheme.typography.headlineMedium,
                            color = MaterialTheme.colorScheme.error,
                        )
                        Spacer(modifier = Modifier.height(8.dp))
                        Text(
                            text = result.message,
                            style = MaterialTheme.typography.bodyLarge,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            textAlign = TextAlign.Center,
                        )
                    }
                    null -> {}
                }

                Spacer(modifier = Modifier.weight(1f))
                Button(
                    onClick = {
                        amountText = ""
                        step = PaymentStep.ENTER_AMOUNT
                        onReset()
                    },
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(56.dp),
                ) {
                    Text("New Transaction")
                }
            }
        }
    }
}

/** Convert string amount (Rs.) to paisa. "10" → 1000, "10.50" → 1050 */
private fun amountToPaisa(text: String): Int {
    if (text.isBlank()) return 0
    val parts = text.split(".")
    val rupees = parts[0].toIntOrNull() ?: 0
    val paise = if (parts.size > 1) {
        val p = parts[1].take(2).padEnd(2, '0')
        p.toIntOrNull() ?: 0
    } else 0
    return rupees * 100 + paise
}
