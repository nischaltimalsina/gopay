// Card types matching backend models
export interface Card {
  id: number;
  uid: string;
  card_type_id: number;
  status: string;
  balance_snapshot: number;
  issued_at: string;
  expires_at?: string;
  region?: string;
  agent_id?: number;
  created_at: string;
}

export interface CardType {
  id: number;
  name: string;
  label: string;
  color: string;
  max_balance: number;
  max_debit_per_txn: number;
  offline_spend_limit: number;
  created_at: string;
}

// Transaction types matching backend models
export interface Transaction {
  id: number;
  card_uid: string;
  terminal_id: number;
  amount: number;
  type: 'debit' | 'credit' | 'refund';
  mac: string;
  sequence_no: number;
  card_counter: number;
  status: string;
  created_at: string;
  synced_at?: string;
}

// Agent types matching backend models
export interface Agent {
  id: number;
  name: string;
  location: string;
  status: string;
  float_account_id?: number;
  created_at: string;
}

// NFC card data read directly from DESFire card (offline)
export interface NFCCardData {
  uid: string;
  cardType: number;
  balance: number; // in paisa
  issueDate: number; // unix timestamp
  expiryDate: number; // unix timestamp
  issuerRegion: number;
  transactions: NFCTransaction[];
}

// Transaction read from card's cyclic log (File 2)
export interface NFCTransaction {
  txnId: number;
  timestamp: number;
  amount: number; // signed: negative=debit, positive=credit
  terminalId: number;
  runningBalance: number;
  txnType: number; // 0x01=purchase, 0x02=topup, 0x03=refund
}

// App settings
export interface AppSettings {
  authEnabled: boolean;
  serverUrl: string;
  lastCardUID?: string;
}
