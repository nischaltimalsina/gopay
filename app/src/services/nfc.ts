import NfcManager, { NfcTech } from 'react-native-nfc-manager';
import type { NFCCardData, NFCTransaction } from '@/types';

// DESFire command constants
const DESFIRE_SELECT_APP = [0x90, 0x5a, 0x00, 0x00, 0x03]; // Select Application
const GPY_AID = [0x47, 0x50, 0x59]; // "GPY" = 0x475059
const DESFIRE_READ_DATA = [0x90, 0xbd, 0x00, 0x00]; // Read Data
const DESFIRE_GET_VALUE = [0x90, 0x6c, 0x00, 0x00]; // Get Value

// File numbers on card
const FILE_METADATA = 0x00; // 18 bytes: CardMetadata
const FILE_BALANCE = 0x01; // Value file: balance in paisa
const FILE_TXN_LOG = 0x02; // Cyclic record file: 10 × 32-byte records

const METADATA_SIZE = 18;
const TXN_RECORD_SIZE = 32;
const MAX_TXN_RECORDS = 10;

class NFCService {
  private supported = false;
  private enabled = false;

  async init(): Promise<boolean> {
    try {
      this.supported = await NfcManager.isSupported();
      if (this.supported) {
        await NfcManager.start();
        this.enabled = await NfcManager.isEnabled();
      }
      return this.supported && this.enabled;
    } catch {
      return false;
    }
  }

  isSupported(): boolean {
    return this.supported;
  }

  isEnabled(): boolean {
    return this.enabled;
  }

  async readCard(): Promise<NFCCardData> {
    try {
      await NfcManager.requestTechnology(NfcTech.IsoDep);

      // Select GPY application
      const selectCmd = [...DESFIRE_SELECT_APP, ...GPY_AID, 0x00];
      const selectResp = await NfcManager.isoDepHandler.transceive(selectCmd);
      assertSuccess(selectResp);

      // Read metadata (File 0, offset 0, length 18)
      const metadata = await this.readFileData(FILE_METADATA, 0, METADATA_SIZE);
      const cardData = parseMetadata(metadata);

      // Read balance (File 1, value file)
      const balance = await this.readValue(FILE_BALANCE);

      // Read transaction log (File 2, up to 10 records)
      const transactions = await this.readTransactionLog();

      return {
        ...cardData,
        balance,
        transactions,
      };
    } finally {
      this.cancelRead();
    }
  }

  private async readFileData(
    fileNo: number,
    offset: number,
    length: number,
  ): Promise<number[]> {
    const offsetBytes = [offset & 0xff, (offset >> 8) & 0xff, (offset >> 16) & 0xff];
    const lengthBytes = [length & 0xff, (length >> 8) & 0xff, (length >> 16) & 0xff];
    const cmd = [
      ...DESFIRE_READ_DATA,
      0x07, // Lc = 7 bytes of data
      fileNo,
      ...offsetBytes,
      ...lengthBytes,
      0x00, // Le
    ];
    const resp = await NfcManager.isoDepHandler.transceive(cmd);
    assertSuccess(resp);
    return resp.slice(0, resp.length - 2); // strip SW1 SW2
  }

  private async readValue(fileNo: number): Promise<number> {
    const cmd = [...DESFIRE_GET_VALUE, 0x01, fileNo, 0x00];
    const resp = await NfcManager.isoDepHandler.transceive(cmd);
    assertSuccess(resp);
    // Value is 4 bytes little-endian signed
    const data = resp.slice(0, 4);
    const buf = new ArrayBuffer(4);
    const view = new DataView(buf);
    data.forEach((b, i) => view.setUint8(i, b));
    return view.getInt32(0, true); // little-endian
  }

  private async readTransactionLog(): Promise<NFCTransaction[]> {
    const transactions: NFCTransaction[] = [];

    for (let i = 0; i < MAX_TXN_RECORDS; i++) {
      try {
        const offset = i * TXN_RECORD_SIZE;
        const record = await this.readFileData(FILE_TXN_LOG, offset, TXN_RECORD_SIZE);

        // Check if record is empty (all zeros)
        if (record.every((b) => b === 0)) break;

        transactions.push(parseTransactionRecord(record));
      } catch {
        // No more records or read error
        break;
      }
    }

    return transactions;
  }

  cancelRead(): void {
    try {
      NfcManager.cancelTechnologyRequest().catch(() => {});
    } catch {
      // ignore
    }
  }
}

/** Assert DESFire response is success (SW 91 00) */
function assertSuccess(resp: number[]): void {
  if (resp.length < 2) throw new Error('Empty NFC response');
  const sw1 = resp[resp.length - 2];
  const sw2 = resp[resp.length - 1];
  if (sw1 !== 0x91 || sw2 !== 0x00) {
    throw new Error(`DESFire error: ${sw1.toString(16)} ${sw2.toString(16)}`);
  }
}

/** Parse 18-byte CardMetadata from DESFire File 0 */
function parseMetadata(data: number[]): Omit<NFCCardData, 'balance' | 'transactions'> {
  if (data.length < METADATA_SIZE) {
    throw new Error(`Metadata too short: ${data.length} bytes`);
  }

  const buf = new ArrayBuffer(METADATA_SIZE);
  const view = new DataView(buf);
  data.slice(0, METADATA_SIZE).forEach((b, i) => view.setUint8(i, b));

  // UID: bytes 0-6 (7 bytes)
  const uidBytes = data.slice(0, 7);
  const uid = uidBytes.map((b) => b.toString(16).padStart(2, '0')).join('').toUpperCase();

  // CardType: byte 7
  const cardType = view.getUint8(7);

  // IssueDate: bytes 8-11 (uint32 LE, unix timestamp)
  const issueDate = view.getUint32(8, true);

  // ExpiryDate: bytes 12-15 (uint32 LE, unix timestamp)
  const expiryDate = view.getUint32(12, true);

  // IssuerRegion: bytes 16-17 (uint16 LE)
  const issuerRegion = view.getUint16(16, true);

  return { uid, cardType, issueDate, expiryDate, issuerRegion };
}

/** Parse 32-byte TransactionRecord from DESFire File 2 */
function parseTransactionRecord(data: number[]): NFCTransaction {
  if (data.length < TXN_RECORD_SIZE) {
    throw new Error(`Transaction record too short: ${data.length} bytes`);
  }

  const buf = new ArrayBuffer(TXN_RECORD_SIZE);
  const view = new DataView(buf);
  data.slice(0, TXN_RECORD_SIZE).forEach((b, i) => view.setUint8(i, b));

  return {
    txnId: view.getUint32(0, true),
    timestamp: view.getUint32(4, true),
    amount: view.getInt32(8, true), // signed: negative = debit
    terminalId: view.getUint32(12, true),
    runningBalance: view.getInt32(16, true),
    txnType: view.getUint8(20),
    // MAC: bytes 21-28 (8 bytes) — not exposed to UI
  };
}

export const nfcService = new NFCService();
