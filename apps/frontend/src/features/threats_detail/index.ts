// index.ts — barrel export untuk module threats-detail
export { default as ThreatsDetailPage } from './components/ThreatsDetailPage';
export { useThreatsDetail } from './hooks/useThreatsDetail';
export { getThreatsDetail } from './api/threatsDetailApi';
export type { ThreatDetail, ThreatDetailResponse, ThreatDetailRequest, ThreatType, SeverityLabel, ActionLabel } from './types';
