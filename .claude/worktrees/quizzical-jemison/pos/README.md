# POS App — Android NFC Payment Terminal

Native Kotlin + Jetpack Compose Android app for merchant point-of-sale.

## Requirements

- Android Studio Ladybug (2024.2) or later
- Android SDK 34
- Kotlin 2.0+
- Physical device with NFC for testing (emulator for UI only)

## Setup

```bash
cd pos/
./gradlew assembleDebug
```

## Architecture

- **Jetpack Compose** — UI framework
- **Room** — Local transaction ledger
- **Hardware Keystore** — StrongBox for device keys
- **NFC** — DESFire EV2/EV3 card communication

## Status

This is a scaffold. NFC and transaction logic will be implemented in Sprint 0.3 and Sprint 1.1.

The POS project requires Android Studio for proper setup with Gradle, SDK management, and emulator configuration. Initialize the project using:

```
Android Studio → New Project → Empty Activity (Compose)
→ Package: com.doqett.gopay.pos
→ Min SDK: API 26 (Android 8.0)
→ Build: Kotlin DSL
```

Then move the generated project files into this `pos/` directory.
