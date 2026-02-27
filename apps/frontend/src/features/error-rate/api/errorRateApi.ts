import { ErrorRateData } from '../error-rate-types';
import { adaptBackendToFrontend } from './errorRateAdapter';

// Mock data untuk development/testing ketika API tidak tersedia
const mockData: ErrorRateData = {
  stats: {
    overallErrorRate: 2.5,
    totalErrors: 124,
    serverErrors5xx: 45,
    clientErrors4xx: 79,
    serverErrorPercent: 36.3,
    clientErrorPercent: 63.7,
    errorRateChange: -0.3,
    totalErrorsChange: 12,
  },
  timeline: [
    { timestamp: '2024-02-03 12:00', errorRate: 2.8, errorCount: 28, totalCount: 1000 },
    { timestamp: '2024-02-03 12:15', errorRate: 2.5, errorCount: 25, totalCount: 1000 },
    { timestamp: '2024-02-03 12:30', errorRate: 2.3, errorCount: 23, totalCount: 1000 },
    { timestamp: '2024-02-03 12:45', errorRate: 2.5, errorCount: 25, totalCount: 1000 },
  ],
  statusDistribution: [
    { statusCode: 500, count: 30, percent: 24.2 },
    { statusCode: 404, count: 50, percent: 40.3 },
    { statusCode: 503, count: 15, percent: 12.1 },
    { statusCode: 400, count: 20, percent: 16.1 },
    { statusCode: 401, count: 9, percent: 7.3 },
  ],
  typeDistribution: [
    { errorType: 'Internal Server Error', count: 45, percent: 36.3 },
    { errorType: 'Not Found', count: 50, percent: 40.3 },
    { errorType: 'Service Unavailable', count: 15, percent: 12.1 },
    { errorType: 'Bad Request', count: 14, percent: 11.3 },
  ],
  recentErrors: [
    {
      timestamp: '2024-02-03 12:45:23',
      endpoint: '/api/users',
      statusCode: 500,
      errorType: 'Internal Server Error',
      message: 'Database connection timeout',
      impact: 'Critical',
    },
    {
      timestamp: '2024-02-03 12:44:10',
      endpoint: '/api/products',
      statusCode: 404,
      errorType: 'Not Found',
      message: 'Resource not found',
      impact: 'Medium',
    },
    {
      timestamp: '2024-02-03 12:43:05',
      endpoint: '/api/orders',
      statusCode: 503,
      errorType: 'Service Unavailable',
      message: 'Service temporarily unavailable',
      impact: 'High',
    },
    {
      timestamp: '2024-02-03 12:42:30',
      endpoint: '/api/auth/login',
      statusCode: 401,
      errorType: 'Unauthorized',
      message: 'Invalid credentials',
      impact: 'Low',
    },
    {
      timestamp: '2024-02-03 12:41:15',
      endpoint: '/api/payments',
      statusCode: 500,
      errorType: 'Internal Server Error',
      message: 'Payment gateway timeout',
      impact: 'Critical',
    },
  ],
  endpointErrorRates: [
    {
      endpoint: '/api/users',
      totalRequests: 5000,
      errors: 50,
      errorRate: 1.0,
      mostCommonError: '500 Internal Server Error',
      status: 'Warning',
    },
    {
      endpoint: '/api/products',
      totalRequests: 10000,
      errors: 30,
      errorRate: 0.3,
      mostCommonError: '404 Not Found',
      status: 'OK',
    },
    {
      endpoint: '/api/orders',
      totalRequests: 3000,
      errors: 25,
      errorRate: 0.83,
      mostCommonError: '503 Service Unavailable',
      status: 'Warning',
    },
    {
      endpoint: '/api/payments',
      totalRequests: 2000,
      errors: 10,
      errorRate: 0.5,
      mostCommonError: '500 Internal Server Error',
      status: 'OK',
    },
    {
      endpoint: '/api/auth/login',
      totalRequests: 8000,
      errors: 9,
      errorRate: 0.11,
      mostCommonError: '401 Unauthorized',
      status: 'OK',
    },
  ],
  topErrorMessages: [
    { rank: 1, message: 'Resource not found', count: 50, percent: 40.3 },
    { rank: 2, message: 'Database connection timeout', count: 45, percent: 36.3 },
    { rank: 3, message: 'Service temporarily unavailable', count: 15, percent: 12.1 },
    { rank: 4, message: 'Bad request parameters', count: 10, percent: 8.1 },
    { rank: 5, message: 'Authentication failed', count: 4, percent: 3.2 },
  ],
  activeAlerts: [
    {
      severity: 'critical',
      title: 'High Error Rate on /api/users',
      description: 'Error rate has exceeded 1% threshold. Immediate attention required.',
      startedAt: '2024-02-03 12:30:00',
    },
    {
      severity: 'warning',
      title: 'Elevated 404 Errors',
      description: 'Increase in Not Found errors detected on product endpoints.',
      startedAt: '2024-02-03 12:15:00',
    },
    {
      severity: 'info',
      title: 'Service Degradation',
      description: 'Intermittent 503 errors on order processing.',
      startedAt: '2024-02-03 12:00:00',
    },
  ],
  lastUpdate: new Date().toLocaleString('id-ID', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }),
};

export const errorRateApi = {
  getErrorRate: async (timeRange: string = '1h'): Promise<ErrorRateData> => {
    try {
      console.log(`Fetching error rate data for timeRange: ${timeRange}`);
      
      // Fetch dari API
      const response = await fetch(`/api/error-rate?timeRange=${timeRange}`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
      });
      
      if (!response.ok) {
        console.warn(`API returned status ${response.status}, using mock data`);
        return mockData;
      }
      
      // Parse raw backend data
      const backendData = await response.json();
      console.log('Raw backend data:', backendData);
      
      // CRITICAL FIX: Transform backend data ke frontend format
      // Ini fix untuk "Cannot read properties of undefined (reading 'toLowerCase')"
      const transformedData = adaptBackendToFrontend(backendData);
      console.log('Transformed data:', transformedData);
      
      return transformedData;
      
    } catch (error) {
      // Jika fetch gagal (network error, CORS, dll), gunakan mock data
      console.error('API fetch failed:', error);
      console.warn('Using mock data as fallback');
      return mockData;
    }
  },
};