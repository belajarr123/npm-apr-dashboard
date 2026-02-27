export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface ErrorRateStats {
  overallErrorRate: number;
  totalErrors: number;
  serverErrors5xx: number;
  clientErrors4xx: number;
  serverErrorPercent: number;
  clientErrorPercent: number;
  errorRateChange: number;
  totalErrorsChange: number;
}

export interface ErrorRatePoint {
  timestamp: string;
  errorRate: number;
  errorCount: number;
  totalCount: number;
}

export interface ErrorStatusDistribution {
  statusCode: number;
  count: number;
  percent: number;
}

export interface ErrorTypeDistribution {
  errorType: string;
  count: number;
  percent: number;
}

export interface RecentError {
  timestamp: string;
  endpoint: string;
  statusCode: number;
  errorType: string;
  message: string;
  impact: string;
}

export interface EndpointErrorRate {
  endpoint: string;
  totalRequests: number;
  errors: number;
  errorRate: number;
  mostCommonError: string;
  status: string;
}

export interface TopErrorMessage {
  rank: number;
  message: string;
  count: number;
  percent: number;
}

export interface ErrorAlert {
  severity: string;
  title: string;
  description: string;
  startedAt: string;
}

export interface ErrorRateData {
  stats: ErrorRateStats;
  timeline: ErrorRatePoint[];
  statusDistribution: ErrorStatusDistribution[];
  typeDistribution: ErrorTypeDistribution[];
  recentErrors: RecentError[];
  endpointErrorRates: EndpointErrorRate[];
  topErrorMessages: TopErrorMessage[];
  activeAlerts: ErrorAlert[];
  lastUpdate: string;
}
