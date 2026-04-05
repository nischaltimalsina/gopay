---
description: "Use when writing Kotlin code for the Android POS app. Covers NFC patterns, offline-first rules, and hardware keystore usage."
applyTo: "pos/**"
---

# POS App Conventions (Kotlin/Android)

- NFC operations: always wrap in try-catch for `TagLostException`, `IOException`
- Card counter: read BEFORE transaction, verify AFTER — never skip
- Room DB: all transaction records stored locally before sync
- Hardware keystore: use `StrongBox` when available, never software-only
- Coroutines: use `Dispatchers.IO` for NFC and DB, `Dispatchers.Main` for UI
- UI: Jetpack Compose with Material 3, large tap targets (min 48dp)
- No network calls during card operations — offline is the default state
- Sync is always a user-initiated or scheduled background action, never blocking
