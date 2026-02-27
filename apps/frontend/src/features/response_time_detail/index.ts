// index.ts — barrel export untuk module response-time
export { default as ResponseTimePage } from './components/ResponseTimePage';
export { useResponseTime } from './hooks/useResponseTime';
export { getResponseTime } from './api/responseTimeApi';
export type { ResponseTimeItem, ResponseTimeResponse, ResponseTimeRequest, LatencyLabel, HttpMethod, StatusClass } from './types';
