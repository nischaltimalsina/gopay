import { api } from './client';
import type { Transaction } from '@/types';

interface ListTransactionsResponse {
  transactions: Transaction[];
  total: number;
}

export async function getTransactions(params?: {
  card_uid?: string;
  terminal_id?: string;
  status?: string;
  type?: string;
  limit?: number;
  offset?: number;
}): Promise<ListTransactionsResponse> {
  const query = new URLSearchParams();
  if (params?.card_uid) query.set('card_uid', params.card_uid);
  if (params?.terminal_id) query.set('terminal_id', params.terminal_id);
  if (params?.status) query.set('status', params.status);
  if (params?.type) query.set('type', params.type);
  if (params?.limit) query.set('limit', String(params.limit));
  if (params?.offset) query.set('offset', String(params.offset));
  const qs = query.toString();
  return api.get<ListTransactionsResponse>(`/transactions${qs ? `?${qs}` : ''}`);
}

export async function getTransaction(id: string): Promise<Transaction> {
  return api.get<Transaction>(`/transactions/${encodeURIComponent(id)}`);
}
