// index.ts — barrel export untuk module unique-ips-detail
export { default as UniqueIPsDetailPage } from './components/UniqueIPsDetailPage';
export { useUniqueIPsDetail } from './hooks/useUniqueIPsDetail';
export { getUniqueIPsDetail } from './api/uniqueIPsDetailApi';
export type {
  UniqueIP,
  UniqueIPResponse,
  UniqueIPRequest,
  Classification,
} from './types';
