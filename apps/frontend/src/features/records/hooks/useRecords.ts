// frontend/records/hooks/useRecords.ts

import { useQuery } from '@tanstack/react-query';
import { getRecords, getAvailableFields } from '../api/recordsApi';
import type { RecordsRequest } from '../types';

export const recordsKeys = {
  all: ['records'] as const,
  list: (req: RecordsRequest) => ['records', 'list', req] as const,
  fields: ['records', 'fields'] as const,
};

export function useRecords(req: RecordsRequest, enabled: boolean) {
  return useQuery({
    queryKey: recordsKeys.list(req),
    queryFn: () => getRecords(req),
    enabled,
    staleTime: 15_000,
    gcTime: 60_000,
    retry: 2,
    retryDelay: (attempt) => Math.min(1000 * 2 ** attempt, 8000),
    select: (data) => ({
      ...data,
      records: (data.records ?? []).map((r) => ({
        ...r,
        timestamp: r.timestamp
          ? new Date(r.timestamp).toLocaleString('id-ID', {
              year: 'numeric',
              month: '2-digit',
              day: '2-digit',
              hour: '2-digit',
              minute: '2-digit',
              second: '2-digit',
            })
          : '-',
        alert_signature: r.alert_signature || '-',
        alert_action:    r.alert_action    || '-',
        alert_category:  r.alert_category  || '-',
        src_country:     r.src_country     || '',
        tactic_name:     r.tactic_name     || '',
        proto: r.proto ? r.proto.toUpperCase() : '-',
      })),
    }),
  });
}

export function useAvailableFields() {
  return useQuery({
    queryKey: recordsKeys.fields,
    queryFn: getAvailableFields,
    staleTime: 5 * 60_000,
    gcTime: 10 * 60_000,
    select: (data) => data.fields ?? [],
  });
}
