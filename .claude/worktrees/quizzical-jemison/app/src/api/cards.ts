import { api } from './client';
import type { Card, CardType } from '@/types';

interface ListCardsResponse {
  cards: Card[];
  total: number;
}

interface ListCardTypesResponse {
  card_types: CardType[];
}

export async function getCard(uid: string): Promise<Card> {
  return api.get<Card>(`/cards/${encodeURIComponent(uid)}`);
}

export async function listCards(params?: {
  status?: string;
  card_type_id?: string;
  limit?: number;
  offset?: number;
}): Promise<ListCardsResponse> {
  const query = new URLSearchParams();
  if (params?.status) query.set('status', params.status);
  if (params?.card_type_id) query.set('card_type_id', params.card_type_id);
  if (params?.limit) query.set('limit', String(params.limit));
  if (params?.offset) query.set('offset', String(params.offset));
  const qs = query.toString();
  return api.get<ListCardsResponse>(`/cards${qs ? `?${qs}` : ''}`);
}

export async function getCardTypes(): Promise<CardType[]> {
  const res = await api.get<ListCardTypesResponse>('/card-types');
  return res.card_types;
}
