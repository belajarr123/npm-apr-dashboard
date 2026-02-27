// index.ts — barrel export untuk module blocked-ips-detail
export { default as BlockedIPsDetailPage } from './components/BlockedIPsDetailPage';
export { useBlockedIPsDetail } from './hooks/useBlockedIPsDetail';
export { getBlockedIPsDetail } from './api/blockedIPsDetailApi';
export type {
  BlockedIP,
  BlockedIPResponse,
  BlockedIPRequest,
  ScoreLevel,
} from './types';
