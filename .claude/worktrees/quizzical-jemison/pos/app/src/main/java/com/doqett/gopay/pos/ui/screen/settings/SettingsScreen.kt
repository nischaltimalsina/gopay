package com.doqett.gopay.pos.ui.screen.settings

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

@Composable
fun SettingsScreen(
    terminalId: Long,
    merchantId: String?,
    serverUrl: String,
    merchantCategory: String,
    isRegistered: Boolean,
    onRegister: (merchantId: String) -> Unit,
    onUpdateServerUrl: (String) -> Unit,
    onUpdateMerchantCategory: (String) -> Unit,
) {
    var merchantIdInput by remember { mutableStateOf(merchantId ?: "") }
    var serverUrlInput by remember { mutableStateOf(serverUrl) }
    var categoryInput by remember { mutableStateOf(merchantCategory) }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
    ) {
        Text(
            text = "Settings",
            style = MaterialTheme.typography.headlineMedium,
        )

        Spacer(modifier = Modifier.height(32.dp))

        // Terminal info
        Text("Terminal", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(8.dp))

        if (isRegistered) {
            Card(
                modifier = Modifier.fillMaxWidth(),
                colors = CardDefaults.cardColors(
                    containerColor = MaterialTheme.colorScheme.primaryContainer,
                ),
            ) {
                Column(modifier = Modifier.padding(16.dp)) {
                    Text("Terminal ID: $terminalId", style = MaterialTheme.typography.bodyLarge)
                    Text("Merchant: ${merchantId ?: "—"}", style = MaterialTheme.typography.bodyMedium)
                    Text("Status: Registered", style = MaterialTheme.typography.bodyMedium)
                }
            }
        } else {
            OutlinedTextField(
                value = merchantIdInput,
                onValueChange = { merchantIdInput = it },
                label = { Text("Merchant ID") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
            )
            Spacer(modifier = Modifier.height(12.dp))
            Button(
                onClick = { onRegister(merchantIdInput) },
                modifier = Modifier.fillMaxWidth().height(48.dp),
                enabled = merchantIdInput.isNotBlank(),
            ) {
                Text("Register Terminal")
            }
        }

        Spacer(modifier = Modifier.height(24.dp))
        HorizontalDivider()
        Spacer(modifier = Modifier.height(24.dp))

        // Server URL
        Text("Server", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(8.dp))

        OutlinedTextField(
            value = serverUrlInput,
            onValueChange = { serverUrlInput = it },
            label = { Text("Server URL") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true,
        )
        Spacer(modifier = Modifier.height(8.dp))
        Button(
            onClick = { onUpdateServerUrl(serverUrlInput) },
            modifier = Modifier.fillMaxWidth().height(48.dp),
        ) {
            Text("Update Server")
        }

        Spacer(modifier = Modifier.height(24.dp))
        HorizontalDivider()
        Spacer(modifier = Modifier.height(24.dp))

        // Merchant category
        Text("Business", style = MaterialTheme.typography.titleMedium)
        Spacer(modifier = Modifier.height(8.dp))

        OutlinedTextField(
            value = categoryInput,
            onValueChange = { categoryInput = it },
            label = { Text("Merchant Category") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true,
            supportingText = { Text("e.g., transport, retail, food") },
        )
        Spacer(modifier = Modifier.height(8.dp))
        Button(
            onClick = { onUpdateMerchantCategory(categoryInput) },
            modifier = Modifier.fillMaxWidth().height(48.dp),
        ) {
            Text("Save Category")
        }

        Spacer(modifier = Modifier.height(32.dp))

        // App info
        Text(
            text = "GoPay POS v1.0.0",
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}
