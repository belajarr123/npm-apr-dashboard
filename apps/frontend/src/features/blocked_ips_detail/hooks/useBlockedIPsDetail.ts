// hooks/useBlockedIPsDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getBlockedIPsDetail } from '../api/blockedIPsDetailApi';
import type {
  BlockedIPRequest,
  BlockedIPResponse,
  BlockedIP,
  ScoreLevel,
} from '../types';

export const blockedIPsDetailKeys = {
  all:  ['blocked-ips-detail'] as const,
  list: (req: BlockedIPRequest) => ['blocked-ips-detail', 'list', req] as const,
};

export function useBlockedIPsDetail(req: BlockedIPRequest) {
  return useQuery<BlockedIPResponse, Error>({
    queryKey:  blockedIPsDetailKeys.list(req),
    queryFn:   () => getBlockedIPsDetail(req),
    placeholderData: keepPreviousData,
    select: (raw): BlockedIPResponse => {
      const blocked_ips: BlockedIP[] = (raw.blocked_ips ?? []).map((ip: BlockedIP) => ({
        ...ip,
        threat_score_level:  (ip.threat_score_level || 'medium') as ScoreLevel,
        threat_score_label:  ip.threat_score_label  || `${ip.threat_score}/100`,
        expires_label:       ip.expires_label        || (ip.is_permanent ? 'Permanent' : '—'),
        source_label:        ip.source_label         || ip.source || '—',
        country:             ip.country              || '—',
        country_flag:        ip.country_flag         || '🌐',
        asn_org:             ip.asn_org              || ip.org_name || ip.asn || '—',
        is_expired:          ip.is_expired           ?? false,
        is_permanent:        ip.is_permanent         ?? !ip.expires_at,
      }));
      return { ...raw, blocked_ips };
    },
    staleTime:       15_000,   // 15s
    refetchInterval: 30_000,   // refresh tiap 30s — blocklist bisa berubah
  });
}
