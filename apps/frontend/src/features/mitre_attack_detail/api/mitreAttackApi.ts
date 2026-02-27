// api/mitreAttackApi.ts
import { apiClient } from '@/lib/apiClient';
import type { MitreAttackRequest, MitreAttackResponse, MitreAlertsRequest, MitreAlertsResponse } from '../types';

export async function getMitreMatrix(req: MitreAttackRequest): Promise<MitreAttackResponse> {
  const p = new URLSearchParams();
  if (req.time_range) p.set('time_range', req.time_range);
  if (req.tactic_id)  p.set('tactic_id',  req.tactic_id);
  if (req.search)     p.set('search',     req.search);
  if (req.source)     p.set('source',     req.source);
  const r = await apiClient.get(`/mitre-attack?${p}`);
  return r.data;
}

export async function getMitreAlerts(req: MitreAlertsRequest): Promise<MitreAlertsResponse> {
  const p = new URLSearchParams();
  p.set('technique_id', req.technique_id);
  if (req.time_range) p.set('time_range', req.time_range);
  if (req.page)       p.set('page',      String(req.page));
  if (req.page_size)  p.set('page_size', String(req.page_size));
  const r = await apiClient.get(`/mitre-attack/alerts?${p}`);
  return r.data;
}
