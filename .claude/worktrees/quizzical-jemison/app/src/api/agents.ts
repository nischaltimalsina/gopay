import { api } from './client';
import type { Agent } from '@/types';

interface ListAgentsResponse {
  agents: Agent[];
  total: number;
}

export async function getAgents(params?: {
  status?: string;
  limit?: number;
  offset?: number;
}): Promise<ListAgentsResponse> {
  const query = new URLSearchParams();
  if (params?.status) query.set('status', params.status);
  if (params?.limit) query.set('limit', String(params.limit));
  if (params?.offset) query.set('offset', String(params.offset));
  const qs = query.toString();
  return api.get<ListAgentsResponse>(`/agents${qs ? `?${qs}` : ''}`);
}

export async function getAgent(id: string): Promise<Agent> {
  return api.get<Agent>(`/agents/${encodeURIComponent(id)}`);
}
