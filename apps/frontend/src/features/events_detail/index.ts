// index.ts — barrel export untuk module events-detail
export { default as EventsDetailPage } from './components/EventsDetailPage';
export { useEventsDetail } from './hooks/useEventsDetail';
export { getEventsDetail } from './api/eventsDetailApi';
export type { EventDetail, EventsDetailResponse, EventsDetailRequest } from './types';
