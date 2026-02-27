// 1. Tipe Dasar untuk Filter dan Pencarian
export type TimeRange = '15m' | '1h' | '6h' | '24h';
export type TraceStatus = 'all' | 'success' | 'error';

// 2. Interface untuk Parameter Pencarian ke API (menggunakan snake_case)
export interface TraceSearchRequest {
  time_range: TimeRange;
  status: TraceStatus;
  service?: string;
  operation?: string;
  min_duration?: number;
  max_duration?: number;
  trace_id?: string;
}

// Alias untuk kompatibilitas jika dibutuhkan di file lain
export type TraceSearchParams = TraceSearchRequest;

// 3. Statistik Utama Dashboard
export interface TracingStats {
  activeTracesPerMin: number;
  avgTraceDurationMs: number;
  slowTracesCount: number;
  slowTracesPercentage: number;
  failedTracesCount: number;
  failedTracesRate: number;
  durationImprovement: number;
}

// 4. Data Trace untuk Tabel
export interface Trace {
  traceId: string;
  service: string;
  operation: string;
  durationMs: number;
  spanCount: number;
  status: 'success' | 'error';
  timestamp: string;
  errorMessage?: string;
}

// 5. Data Span untuk Detail Timeline
export interface Span {
  spanId: string;
  parentSpanId?: string;
  service: string;
  operation: string;
  durationMs: number;
  startTimeMs: number;
  status: 'success' | 'error';
  tags?: Record<string, string>;
  level: number;
}

// 6. Detail Lengkap Sebuah Trace
export interface TraceDetails {
  traceId: string;
  totalDurationMs: number;
  totalSpans: number;
  servicesInvolved: number;
  status: string;
  startedAt: string;
  spans: Span[];
}

// 7. Dependensi Antar Layanan (Graph)
export interface ServiceDependency {
  fromService: string;
  toService: string;
  requestRate: number;
}

// 8. Distribusi Durasi (Histogram)
export interface DurationBucket {
  minMs: number;
  maxMs: number;
  count: number;
}

// 9. Statistik per Layanan
export interface ServiceStats {
  service: string;
  requestRate: number;
  avgDuration: number;
  errorRate: number;
}

// 10. Struktur Data Utama (Wrapper API Response)
export interface TransactionTracingData {
  lastUpdate: string;
  stats: TracingStats;
  recentTraces: Trace[];
  serviceDependencies: ServiceDependency[];
  durationDistribution: DurationBucket[];
  serviceStats: ServiceStats[];
}