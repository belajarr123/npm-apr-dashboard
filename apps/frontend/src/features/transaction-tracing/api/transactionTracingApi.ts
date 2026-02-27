import { TransactionTracingData, TraceDetails, TraceSearchParams } from '../transaction-tracing-types';

const mockData: TransactionTracingData = {
  lastUpdate: '24 Jan 2026, 11:45:23 WIB',
  stats: {
    activeTracesPerMin: 12400,
    avgTraceDurationMs: 234,
    slowTracesCount: 847,
    slowTracesPercentage: 6.8,
    failedTracesCount: 423,
    failedTracesRate: 3.4,
    durationImprovement: -23,
  },
  recentTraces: [
    {
      traceId: 'a1b2c3d4e5f6',
      service: 'api-gateway',
      operation: 'POST /api/checkout',
      durationMs: 1234,
      spanCount: 12,
      status: 'error',
      timestamp: '11:44:15',
      errorMessage: 'Payment gateway timeout',
    },
    {
      traceId: 'f6e5d4c3b2a1',
      service: 'user-service',
      operation: 'GET /api/users/123',
      durationMs: 45,
      spanCount: 4,
      status: 'success',
      timestamp: '11:43:52',
    },
    {
      traceId: '9a8b7c6d5e4f',
      service: 'order-service',
      operation: 'POST /api/orders',
      durationMs: 567,
      spanCount: 8,
      status: 'success',
      timestamp: '11:43:28',
    },
    {
      traceId: '1f2e3d4c5b6a',
      service: 'payment-service',
      operation: 'POST /api/payment/process',
      durationMs: 1567,
      spanCount: 15,
      status: 'success',
      timestamp: '11:42:45',
    },
    {
      traceId: '6a5b4c3d2e1f',
      service: 'api-gateway',
      operation: 'GET /api/products',
      durationMs: 89,
      spanCount: 5,
      status: 'success',
      timestamp: '11:42:12',
    },
  ],
  serviceDependencies: [
    { fromService: 'api-gateway', toService: 'user-service', requestRate: 8200 },
    { fromService: 'api-gateway', toService: 'order-service', requestRate: 3400 },
    { fromService: 'order-service', toService: 'payment-service', requestRate: 2100 },
    { fromService: 'user-service', toService: 'postgres-db', requestRate: 5600 },
  ],
  durationDistribution: [
    { minMs: 0, maxMs: 100, count: 4523 },
    { minMs: 100, maxMs: 200, count: 2341 },
    { minMs: 200, maxMs: 500, count: 1876 },
    { minMs: 500, maxMs: 1000, count: 934 },
    { minMs: 1000, maxMs: 2000, count: 456 },
    { minMs: 2000, maxMs: 5000, count: 234 },
  ],
  serviceStats: [
    { service: 'api-gateway', requestRate: 12400, avgDuration: 156, errorRate: 2.3 },
    { service: 'user-service', requestRate: 8200, avgDuration: 67, errorRate: 1.2 },
    { service: 'order-service', requestRate: 3400, avgDuration: 234, errorRate: 3.4 },
    { service: 'payment-service', requestRate: 2100, avgDuration: 567, errorRate: 4.5 },
    { service: 'notification-service', requestRate: 1800, avgDuration: 123, errorRate: 1.8 },
  ],
};

const mockTraceDetails: TraceDetails = {
  traceId: 'a1b2c3d4e5f6',
  totalDurationMs: 1234,
  totalSpans: 12,
  servicesInvolved: 5,
  status: 'error',
  startedAt: '11:44:15.234',
  spans: [
    {
      spanId: 'span-001',
      service: 'api-gateway',
      operation: 'POST /api/checkout',
      durationMs: 1234,
      startTimeMs: 0,
      status: 'error',
      level: 0,
    },
    {
      spanId: 'span-002',
      parentSpanId: 'span-001',
      service: 'user-service',
      operation: 'GET /users/verify',
      durationMs: 45,
      startTimeMs: 25,
      status: 'success',
      level: 1,
    },
    {
      spanId: 'span-003',
      parentSpanId: 'span-002',
      service: 'postgres-db',
      operation: 'SELECT FROM users',
      durationMs: 23,
      startTimeMs: 35,
      status: 'success',
      level: 2,
    },
    {
      spanId: 'span-004',
      parentSpanId: 'span-001',
      service: 'order-service',
      operation: 'POST /orders/create',
      durationMs: 456,
      startTimeMs: 80,
      status: 'success',
      level: 1,
    },
    {
      spanId: 'span-005',
      parentSpanId: 'span-004',
      service: 'postgres-db',
      operation: 'INSERT INTO orders',
      durationMs: 234,
      startTimeMs: 120,
      status: 'success',
      level: 2,
    },
    {
      spanId: 'span-006',
      parentSpanId: 'span-001',
      service: 'payment-service',
      operation: 'POST /payment/process',
      durationMs: 789,
      startTimeMs: 550,
      status: 'error',
      level: 1,
      tags: { error: 'Gateway timeout' },
    },
  ],
};

export const transactionTracingApi = {
  getTransactionTracingData: async (): Promise<TransactionTracingData> => {
    try {
      const response = await fetch('/api/transaction-tracing-data');
      
      if (!response.ok) {
        console.warn(`API returned status ${response.status}, using mock data`);
        return mockData;
      }
      
      const data = await response.json();
      return data;
    } catch (error) {
      console.warn('API fetch failed, using mock data:', error);
      return mockData;
    }
  },

  getTraceDetails: async (traceId: string): Promise<TraceDetails> => {
    try {
      const response = await fetch(`/api/transaction-tracing/trace/${traceId}`);
      
      if (!response.ok) {
        console.warn(`API returned status ${response.status}, using mock data`);
        return mockTraceDetails;
      }
      
      const data = await response.json();
      return data;
    } catch (error) {
      console.warn('API fetch failed, using mock data:', error);
      return mockTraceDetails;
    }
  },

  searchTraces: async (params: TraceSearchParams): Promise<TransactionTracingData> => {
    try {
      const queryParams = new URLSearchParams();
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== '') {
          queryParams.append(key, String(value));
        }
      });

      const response = await fetch(`/api/transaction-tracing-data?${queryParams}`);
      
      if (!response.ok) {
        console.warn(`API returned status ${response.status}, using mock data`);
        return mockData;
      }
      
      const data = await response.json();
      return data;
    } catch (error) {
      console.warn('API fetch failed, using mock data:', error);
      return mockData;
    }
  },
};
