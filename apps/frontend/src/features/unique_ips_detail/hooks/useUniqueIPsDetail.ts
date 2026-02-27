// hooks/useUniqueIPsDetail.ts
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { getUniqueIPsDetail } from '../api/uniqueIPsDetailApi';
import type {
  UniqueIPRequest,
  UniqueIPResponse,
  UniqueIP,
  Classification,
} from '../types';

export const uniqueIPsDetailKeys = {
  all:  ['unique-ips-detail'] as const,
  list: (req: UniqueIPRequest) => ['unique-ips-detail', 'list', req] as const,
};

export function useUniqueIPsDetail(req: UniqueIPRequest) {
  return useQuery<UniqueIPResponse, Error>({
    queryKey:  uniqueIPsDetailKeys.list(req),
    queryFn:   () => getUniqueIPsDetail(req),
    placeholderData: keepPreviousData,
    select: (raw): UniqueIPResponse => {
      const ips: UniqueIP[] = (raw.ips ?? []).map((ip: UniqueIP) => ({
        ...ip,
        classification:       (ip.classification || 'safe') as Classification,
        classification_label: ip.classification_label || 'Safe',
        country:              ip.country      || (ip.is_internal ? 'Internal' : '—'),
        country_flag:         ip.country_flag || (ip.is_internal ? '🏢' : '🌐'),
        asn_org:              ip.asn_org      || ip.org_name || ip.asn || '—',
        bytes_label:          ip.bytes_label  || '—',
        connections:          ip.connections  ?? 0,
        is_tor:               ip.is_tor       ?? false,
        is_vpn:               ip.is_vpn       ?? false,
      }));
      return { ...raw, ips };
    },
    staleTime:       30_000,  // 30s — aggregation berat, jangan terlalu sering
    refetchInterval: 60_000,  // refresh tiap 1 menit
  });
}
