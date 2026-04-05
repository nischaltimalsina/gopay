package com.doqett.gopay.pos.nfc

/** DESFire EV2/EV3 APDU command and status constants matching Go pkg/desfire/. */
object DESFireConstants {
    // Application ID for GoPay ("GPY" = 0x47 0x50 0x59)
    val APP_ID = byteArrayOf(0x47, 0x50, 0x59)

    // DESFire commands (INS byte in ISO 7816-4 wrapper)
    const val CMD_SELECT_APPLICATION: Byte = 0x5A
    const val CMD_AUTHENTICATE_AES: Byte = 0xAA.toByte()
    const val CMD_GET_VALUE: Byte = 0x6C
    const val CMD_DEBIT: Byte = 0xDC.toByte()
    const val CMD_CREDIT: Byte = 0x0C
    const val CMD_COMMIT_TRANSACTION: Byte = 0xC7.toByte()
    const val CMD_ABORT_TRANSACTION: Byte = 0xA7.toByte()
    const val CMD_READ_DATA: Byte = 0xBD.toByte()
    const val CMD_WRITE_DATA: Byte = 0x3D
    const val CMD_READ_RECORDS: Byte = 0xBB.toByte()
    const val CMD_GET_FILE_SETTINGS: Byte = 0xF5.toByte()
    const val CMD_GET_VERSION: Byte = 0x60

    // Status words (SW2 in DESFire wrapped response)
    const val STATUS_OK: Byte = 0x00
    const val STATUS_ADDITIONAL_FRAME: Byte = 0xAF.toByte()
    const val STATUS_AUTH_ERROR: Byte = 0xAE.toByte()
    const val STATUS_PERMISSION_DENIED: Byte = 0x9D.toByte()
    const val STATUS_BOUNDARY_ERROR: Byte = 0xBE.toByte()
    const val STATUS_INTEGRITY_ERROR: Byte = 0x1E

    // File numbers on card
    const val FILE_METADATA: Byte = 0x00
    const val FILE_BALANCE: Byte = 0x01
    const val FILE_TRANSACTION_LOG: Byte = 0x02
    const val FILE_BLACKLIST_VER: Byte = 0x03

    // Card types
    const val CARD_TYPE_GENERAL: Byte = 0x01
    const val CARD_TYPE_STUDENT: Byte = 0x02
    const val CARD_TYPE_SENIOR: Byte = 0x03

    // Transaction types
    const val TXN_TYPE_PURCHASE: Byte = 0x01
    const val TXN_TYPE_TOPUP: Byte = 0x02
    const val TXN_TYPE_REFUND: Byte = 0x03

    // Data sizes
    const val METADATA_SIZE = 18
    const val TXN_RECORD_SIZE = 32
    const val MAX_TXN_RECORDS = 10
    const val MAC_SIZE = 8
}
