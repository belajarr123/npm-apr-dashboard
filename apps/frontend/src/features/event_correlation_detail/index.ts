// index.ts — barrel export untuk module event-correlation-detail
export { default as EventCorrelationDetailPage } from './components/EventCorrelationDetailPage';
export { useEventCorrelationDetail } from './hooks/useEventCorrelationDetail';
export { getEventCorrelationDetail } from './api/eventCorrelationDetailApi';
export type {
  CorrelationDetailResponse,
  CorrelationEvent,
  AttackStep,
  TimelineEvent,
  AffectedHost,
  CorrelatedEvent,
  MitreTechnique,
  ScoreComponent,
  NetworkContext,
  RecommendedAction,
  Severity,
  CorrelationStatus,
} from './types';
