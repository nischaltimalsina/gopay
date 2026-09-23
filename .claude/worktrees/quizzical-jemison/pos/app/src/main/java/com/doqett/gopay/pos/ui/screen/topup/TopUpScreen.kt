package com.doqett.gopay.pos.ui.screen.topup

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

enum class TopUpStep {
    ENTER_AMOUNT,
    WAITING_FOR_CARD,
    CARD_READ,
    PROCESSING,
    RESULT,
}

@Composable
fun TopUpScreen(
    cardReadResult: CardReadResult?,
    creditResult: DebitResult?,
    isProcessing: Boolean,
    onRequestCardTap: () -> Unit,
    onCredit: (amount: Int) -> Unit,
    onReset: () -> Unit,
) {
    var amountText by remember { mutableStateOf("") }
    var step by remember { mutableStateOf(TopUpStep.ENTER_AMOUNT) }

    LaunchedEffect(cardReadResult) {
        if (cardReadResult is CardReadResult.Success && step == TopUpStep.WAITING_FOR_CARD) {
            step = TopUpStep.CARD_READ
        }
    }

    LaunchedEffect(creditResult) {
        if (creditResult != null && step == TopUpStep.PROCESSING) {
            step = TopUpStep.RESULT
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        when (step) {
            TopUpStep.ENTER_AMOUNT -> {
                Spacer(modifier = Modifier.height(48.dp))
                Text(
                    text = "Top Up Card",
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

                Spacer(modifier = Modifier.weight(1f))

                val paisa = amountToPaisa(amountText)
                Button(
                    onClick = {
                        step = TopUpStep.WAITING_FOR_CARD
                        onRequestCardTap()
                    },
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(56.dp),
                    enabled = paisa > 0,
                    colors = ButtonDefaults.buttonColors(
                        containerColor = MaterialTheme.colorScheme.secondary,
                    ),
                ) {
                    Text("Top Up ${if (paisa > 0) formatPaisa(paisa) else ""}")
                }
            }

            TopUpStep.WAITING_FOR_CARD -> {
                NFCPromptDialog(
                    title = "Tap Card for Top Up",
                    message = "Hold the card against the device\n\nAmount: ${formatPaisa(amountToPaisa(amountText))}",
                    onDismiss = { step = TopUpStep.ENTER_AMOUNT },
                )
            }

            TopUpStep.CARD_READ -> {
                val result = cardReadResult as? CardReadResult.Success
                if (result != null) {
                    Spacer(modifier = Modifier.height(24.dp))
                    CardInfoCard(metadata = result.metadata, balance = result.balance)
                    Spacer(modifier = Modifier.height(24.dp))

                    val paisa = amountToPaisa(amountText)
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
                            Text("Top Up Amount", style = MaterialTheme.typography.labelLarge)
                            Text(
                                text = "+${formatPaisa(paisa)}",
                                style = MaterialTheme.typography.headlineLarge,
                                fontWeight = FontWeight.Bold,
                                color = MaterialTheme.colorScheme.primary,
                            )
                            Spacer(modifier = Modifier.height(8.dp))
                            Text(
                                text = "New balance: ${formatPaisa(result.balance + paisa)}",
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
                                step = TopUpStep.ENTER_AMOUNT
                                onReset()
                            },
                            modifier = Modifier.weight(1f).height(56.dp),
                        ) {
                            Text("Cancel")
                        }
                        Button(
                            onClick = {
                                step = TopUpStep.PROCESSING
                                onCredit(paisa)
                            },
                            modifier = Modifier.weight(1f).height(56.dp),
                            colors = ButtonDefaults.buttonColors(
                                containerColor = MaterialTheme.colorScheme.secondary,
                            ),
                        ) {
                            Text("Confirm Top Up")
                        }
                    }
                }
            }

            TopUpStep.PROCESSING -> {
                Spacer(modifier = Modifier.weight(1f))
                CircularProgressIndicator(modifier = Modifier.size(64.dp))
                Spacer(modifier = Modifier.height(16.dp))
                Text("Processing top up…", style = MaterialTheme.typography.titleLarge)
                Spacer(modifier = Modifier.weight(1f))
            }

            TopUpStep.RESULT -> {
                Spacer(modifier = Modifier.height(48.dp))
                when (val result = creditResult) {
                    is DebitResult.Success -> {
                        Text("✓", style = MaterialTheme.typography.displayLarge, color = MaterialTheme.colorScheme.primary)
                        Spacer(modifier = Modifier.height(16.dp))
                        Text("Top Up Successful", style = MaterialTheme.typography.headlineMedium, color = MaterialTheme.colorScheme.primary)
                        Spacer(modifier = Modifier.height(24.dp))
                        Text("+${formatPaisa(result.record.amount)}", style = MaterialTheme.typography.headlineLarge, fontWeight = FontWeight.Bold)
                        Spacer(modifier = Modifier.height(8.dp))
                        Text("New balance: ${formatPaisa(result.newBalance)}", style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    is DebitResult.Error -> {
                        Text("✕", style = MaterialTheme.typography.displayLarge, color = MaterialTheme.colorScheme.error)
                        Spacer(modifier = Modifier.height(16.dp))
                        Text("Top Up Failed", style = MaterialTheme.typography.headlineMedium, color = MaterialTheme.colorScheme.error)
                        Spacer(modifier = Modifier.height(8.dp))
                        Text(result.message, style = MaterialTheme.typography.bodyLarge, textAlign = TextAlign.Center)
                    }
                    else -> {}
                }

                Spacer(modifier = Modifier.weight(1f))
                Button(
                    onClick = {
                        amountText = ""
                        step = TopUpStep.ENTER_AMOUNT
                        onReset()
                    },
                    modifier = Modifier.fillMaxWidth().height(56.dp),
                ) {
                    Text("New Top Up")
                }
            }
        }
    }
}

private fun amountToPaisa(text: String): Int {
    if (text.isBlank()) return 0
    val parts = text.split(".")
    val rupees = parts[0].toIntOrNull() ?: 0
    val paise = if (parts.size > 1) parts[1].take(2).padEnd(2, '0').toIntOrNull() ?: 0 else 0
    return rupees * 100 + paise
}
