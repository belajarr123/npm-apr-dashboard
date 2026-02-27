export interface APMDashboard {
  stats: APMStats;
  application_health: ApplicationHealth[];
  top_transactions: TopTransaction[];
  external_services: ExternalService[];
  ux_metrics: UXMetric[];
  resource_usage: ResourceUsage[];
  response_timeline: ResponseTimeline[];
  error_distribution: ErrorDistribution[];
  throughput: ThroughputData[];
  recent_errors: ErrorEntry[];
  database_performance: DatabasePerf[];
  last_update: string;
}

export interface APMStats {
  overall_health: number;
  health_change: number;
  avg_response_time: number;
  response_change: number;
  error_rate: number;
  error_rate_change: number;
  active_users: number;
  active_user_change: number;
}

export interface ApplicationHealth {
  name: string;
  status: 'healthy' | 'warning' | 'critical';
  uptime: number;
  last_check: string;
}

export interface TopTransaction {
  name: string;
  requests_per_min: number;
  avg_response_time: number;
  p95_response_time: number;
  error_rate: number;
  apdex: number;
  apdex_score: number;
  status: string;
  avg_response: number;
  p95_latency: number;
}

export interface ExternalService {
  service: string;
  requests_per_min: number;
  avg_latency: number;
  success_rate: number;
  status: string;
}

export interface UXMetric {
  name: string;
  value: number;
  percentage: number;
  description: string;
  status: string;
}

export interface ResourceUsage {
  name: string;
  percentage: number;
  detail: string;
  value: number;
  total: number;
}

export interface ResponseTimeline {
  timestamp: string;
  avg_response: number;
  p95_response: number;
  p99_response: number;
}

export interface ErrorDistribution {
  error_type: string;
  count: number;
}

export interface ThroughputData {
  timestamp: string;
  requests_per_sec: number;
}

export interface ErrorEntry {
  timestamp: string;
  error_type: string;
  category: string;
  endpoint: string;
  message: string;
  count: number;
  user_impact: string;
}

export interface DatabasePerf {
  database: string;
  queries_per_sec: number;
  avg_query_time: number;
  slow_queries: number;
  status: string;
}