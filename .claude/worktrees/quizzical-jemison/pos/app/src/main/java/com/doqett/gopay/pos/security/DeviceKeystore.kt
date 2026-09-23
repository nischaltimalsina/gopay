package com.doqett.gopay.pos.security

import android.content.Context
import android.os.Build
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.Signature
import java.security.cert.Certificate

/**
 * Hardware-backed keystore for device binding and transaction signing.
 * Uses Android Keystore with StrongBox when available.
 */
class DeviceKeystore(private val context: Context) {

    companion object {
        private const val KEYSTORE_PROVIDER = "AndroidKeyStore"
        private const val DEVICE_KEY_ALIAS = "gopay_device_key"
        private const val SIGNING_ALGORITHM = "SHA256withECDSA"
    }

    private val keyStore: KeyStore = KeyStore.getInstance(KEYSTORE_PROVIDER).apply { load(null) }

    /** True if device key pair exists. */
    fun hasDeviceKey(): Boolean = keyStore.containsAlias(DEVICE_KEY_ALIAS)

    /**
     * Generate device key pair for terminal binding.
     * Uses StrongBox (hardware-backed) on supported devices.
     */
    fun generateDeviceKey() {
        if (hasDeviceKey()) return

        val specBuilder = KeyGenParameterSpec.Builder(
            DEVICE_KEY_ALIAS,
            KeyProperties.PURPOSE_SIGN or KeyProperties.PURPOSE_VERIFY
        )
            .setDigests(KeyProperties.DIGEST_SHA256)
            .setAlgorithmParameterSpec(java.security.spec.ECGenParameterSpec("secp256r1"))

        // Use StrongBox if available (Android 9+)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            specBuilder.setIsStrongBoxBacked(true)
        }

        try {
            val keyPairGenerator = KeyPairGenerator.getInstance(
                KeyProperties.KEY_ALGORITHM_EC,
                KEYSTORE_PROVIDER
            )
            keyPairGenerator.initialize(specBuilder.build())
            keyPairGenerator.generateKeyPair()
        } catch (e: Exception) {
            // StrongBox not supported — fall back to TEE
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                val fallbackSpec = KeyGenParameterSpec.Builder(
                    DEVICE_KEY_ALIAS,
                    KeyProperties.PURPOSE_SIGN or KeyProperties.PURPOSE_VERIFY
                )
                    .setDigests(KeyProperties.DIGEST_SHA256)
                    .setAlgorithmParameterSpec(java.security.spec.ECGenParameterSpec("secp256r1"))
                    .build()

                val keyPairGenerator = KeyPairGenerator.getInstance(
                    KeyProperties.KEY_ALGORITHM_EC,
                    KEYSTORE_PROVIDER
                )
                keyPairGenerator.initialize(fallbackSpec)
                keyPairGenerator.generateKeyPair()
            } else {
                throw e
            }
        }
    }

    /** Sign data with the device private key. Returns DER-encoded ECDSA signature. */
    fun sign(data: ByteArray): ByteArray {
        val entry = keyStore.getEntry(DEVICE_KEY_ALIAS, null) as KeyStore.PrivateKeyEntry
        val signature = Signature.getInstance(SIGNING_ALGORITHM)
        signature.initSign(entry.privateKey)
        signature.update(data)
        return signature.sign()
    }

    /** Get the attestation certificate chain for terminal registration. */
    fun getAttestationCertChain(): Array<Certificate> {
        return keyStore.getCertificateChain(DEVICE_KEY_ALIAS)
            ?: throw IllegalStateException("No certificate chain for device key")
    }

    /** Get the device public key certificate (PEM-encoded). */
    fun getDeviceCertPem(): String {
        val cert = keyStore.getCertificate(DEVICE_KEY_ALIAS)
            ?: throw IllegalStateException("No device certificate")
        val encoded = android.util.Base64.encodeToString(cert.encoded, android.util.Base64.NO_WRAP)
        return "-----BEGIN CERTIFICATE-----\n$encoded\n-----END CERTIFICATE-----"
    }

    /** Get a stable device fingerprint for sync requests. */
    fun getDeviceFingerprint(): String {
        val cert = keyStore.getCertificate(DEVICE_KEY_ALIAS)
            ?: throw IllegalStateException("No device certificate")
        val digest = java.security.MessageDigest.getInstance("SHA-256")
        val hash = digest.digest(cert.encoded)
        return hash.joinToString("") { "%02x".format(it) }
    }
}
