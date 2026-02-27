// hooks/useMitreAttack.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getMitreMatrix, getMitreAlerts } from '../api/mitreAttackApi';
import type {
  MitreAttackRequest, MitreAttackResponse,
  MitreAlertsRequest, MitreAlertsResponse,
  TacticNode,
} from '../types';

export const mitreKeys = {
  all:    ['mitre-attack'] as const,
  matrix: (req: MitreAttackRequest)  => ['mitre-attack', 'matrix', req]  as const,
  alerts: (req: MitreAlertsRequest)  => ['mitre-attack', 'alerts', req]  as const,
};

// ── Matrix query — berat, stale 30 detik sesuai cache backend ──
export function useMitreMatrix(req: MitreAttackRequest) {
  return useQuery<MitreAttackResponse, Error>({
    queryKey:        mitreKeys.matrix(req),
    queryFn:         () => getMitreMatrix(req),
    placeholderData: keepPreviousData,
    select: (raw): MitreAttackResponse => ({
      ...raw,
      tactics:     raw.tactics     ?? [],
      top_src_ips: raw.top_src_ips ?? [],
      timeline:    raw.timeline    ?? [],
    }),
    staleTime:       30_000,
    refetchInterval: 60_000,  // matrix jarang berubah, refresh tiap 1 menit
  });
}

// ── Alerts drill-down — lighter, hanya di-fetch saat user klik technique ──
export function useMitreAlerts(req: MitreAlertsRequest, enabled: boolean) {
  return useQuery<MitreAlertsResponse, Error>({
    queryKey:        mitreKeys.alerts(req),
    queryFn:         () => getMitreAlerts(req),
    enabled,                   // hanya fetch jika drawer terbuka
    placeholderData: keepPreviousData,
    select: (raw): MitreAlertsResponse => ({
      ...raw,
      alerts: (raw.alerts ?? []).map(a => ({
        ...a,
        severity_label: a.severity_label || 'info',
        src_ip:         a.src_ip  || '',
        dest_ip:        a.dest_ip || '',
        alert_name:     a.alert_name || a.technique_name || '',
      })),
    }),
    staleTime: 15_000,
  });
}

// ── Helper: hitung max count di seluruh matrix (untuk heatmap normalisasi) ──
export function useMaxTechniqueCount(tactics: TacticNode[]): number {
  let max = 0;
  for (const t of tactics) {
    for (const tech of t.techniques) {
      if (tech.count > max) max = tech.count;
    }
  }
  return max;
}
