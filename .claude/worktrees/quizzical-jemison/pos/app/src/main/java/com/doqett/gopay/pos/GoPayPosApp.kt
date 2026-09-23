package com.doqett.gopay.pos

import android.app.Application
import com.doqett.gopay.pos.data.local.GoPayDatabase
import com.doqett.gopay.pos.security.DeviceKeystore
import com.doqett.gopay.pos.sync.SyncManager

class GoPayPosApp : Application() {

    lateinit var database: GoPayDatabase
        private set

    lateinit var keystore: DeviceKeystore
        private set

    lateinit var syncManager: SyncManager
        private set

    override fun onCreate() {
        super.onCreate()

        database = GoPayDatabase.getInstance(this)
        keystore = DeviceKeystore(this)
        syncManager = SyncManager(this, database, keystore)

        // Generate device key on first launch
        try {
            keystore.generateDeviceKey()
        } catch (_: Exception) {
            // Will retry on terminal registration
        }
    }
}
