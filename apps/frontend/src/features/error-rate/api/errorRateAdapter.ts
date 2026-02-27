import { ErrorRateData, ErrorRateStats, RecentError, EndpointErrorRate, TopErrorMessage, ErrorAlert } from '../error-rate-types';

/**
 * Adapter untuk transform data dari backend Go ke format yang di-expect frontend
 * Ini fix untuk issue: "Cannot read properties of undefined (reading 'toLowerCase')"
 */

// Helper: Calculate percentage
function calculatePercent(value: number, total: number): number {
  if (total === 0) return 0;
  return Number(((value / total) * 100).toFixed(1));
}

// Helper: Get error type dari status code
function getErrorType(statusCode: number): string {
  if (statusCode >= 500) return 'Server Error';
  if (statusCode === 404) return 'Not Found';
  if (statusCode === 403) return 'Forbidden';
  if (statusCode === 401) return 'Unauthorized';
  if (statusCode === 400) return 'Bad Request';
  if (statusCode >= 400) return 'Client Error';
  return 'Unknown Error';
}

// Helper: Get impact level dari status code
function getImpact(statusCode: number): string {
  if (statusCode >= 500) return 'Critical';
  if (statusCode === 503) return 'High';
  if (statusCode === 404) return 'Medium';
  if (statusCode >= 400) return 'Low';
  return 'Low';
}

// Helper: Get most common error berdasarkan error rate
function getMostCommonError(errorRate: number): string {
  if (errorRate > 5) return '500 Internal Server Error';
  if (errorRate > 2) return '503 Service Unavailable';
  if (errorRate > 1) return '404 Not Found';
  if (errorRate > 0.5) return '400 Bad Request';
  return 'Various errors';
}

// Helper: Get status berdasarkan error rate
function getStatus(errorRate: number): string {
  if (errorRate > 5) return 'Critical';
  if (errorRate > 2) return 'Warning';
  return 'OK';
}

/**
 * Main adapter function
 * Transform backend response ke frontend format
 */
export function adaptBackendToFrontend(backendData: any): ErrorRateData {
  // Defensive: ensure backendData exists
  if (!backendData) {
    return createEmptyData();
  }

  // Transform stats
  const stats: ErrorRateStats = {
    overallErrorRate: backendData.stats?.errorRate || 0,
    totalErrors: backendData.stats?.totalErrors || 0,
    serverErrors5xx: backendData.stats?.status5xx || 0,
    clientErrors4xx: backendData.stats?.status4xx || 0,
    serverErrorPercent: calculatePercent(
      backendData.stats?.status5xx || 0,
      backendData.stats?.totalErrors || 0
    ),
    clientErrorPercent: calculatePercent(
      backendData.stats?.status4xx || 0,
      backendData.stats?.totalErrors || 0
    ),
    errorRateChange: 0, // Backend tidak provide, default 0
    totalErrorsChange: 0, // Backend tidak provide, default 0
  };

  // Transform recent errors
  const recentErrors: RecentError[] = (backendData.recentErrors || []).map((err: any) => ({
    timestamp: err.timestamp || new Date().toISOString(),
    endpoint: err.endpoint || '/',
    statusCode: err.statusCode || 500,
    errorType: getErrorType(err.statusCode || 500),
    message: err.message || 'Unknown error',
    impact: getImpact(err.statusCode || 500),
  }));

  // Transform endpoint error rates - CRITICAL FIX untuk .toLowerCase() crash
  const endpointErrorRates: EndpointErrorRate[] = (backendData.endpointErrorRates || []).map((ep: any) => {
    const errorRate = ep.errorRate || 0;
    return {
      endpoint: ep.endpoint || '/',
      totalRequests: ep.totalCount || 0, // Backend field: totalCount
      errors: ep.errorCount || 0,         // Backend field: errorCount
      errorRate: errorRate,
      mostCommonError: getMostCommonError(errorRate),
      status: getStatus(errorRate), // 👈 INI YANG FIX CRASH!
    };
  });

  // Transform top error messages
  const topErrorMessages: TopErrorMessage[] = (backendData.topErrorMessages || []).map((msg: any, idx: number) => ({
    rank: idx + 1,
    message: msg.message || 'Unknown',
    count: msg.count || 0,
    percent: calculatePercent(msg.count || 0, backendData.stats?.totalErrors || 0),
  }));

  // Transform timeline (jika ada)
  const timeline = (backendData.timeline || []).map((point: any) => ({
    timestamp: point.timestamp || new Date().toISOString(),
    errorRate: point.errorRate || 0,
    errorCount: point.errorCount || 0,
    totalCount: point.requestCount || 0,
  }));

  // Transform status distribution (jika ada)
  const statusDistribution = (backendData.statusDistribution || []).map((dist: any) => ({
    statusCode: dist.statusCode || 0,
    count: dist.count || 0,
    percent: dist.percentage || 0,
  }));

  // Transform type distribution (jika ada)
  const typeDistribution = (backendData.typeDistribution || []).map((dist: any) => ({
    errorType: dist.errorType || 'Unknown',
    count: dist.count || 0,
    percent: dist.percentage || 0,
  }));

  // Transform active alerts
  const activeAlerts: ErrorAlert[] = (backendData.alerts || []).map((alert: any) => ({
    severity: (alert.severity || 'info').toLowerCase(),
    title: alert.message || 'Unknown Alert',
    description: `${alert.endpoint || 'System'} - Error rate: ${(alert.errorRate || 0).toFixed(1)}%`,
    startedAt: alert.timestamp || new Date().toISOString(),
  }));

  // Last update
  const lastUpdate = new Date().toLocaleString('id-ID', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });

  return {
    stats,
    timeline,
    statusDistribution,
    typeDistribution,
    recentErrors,
    endpointErrorRates,
    topErrorMessages,
    activeAlerts,
    lastUpdate,
  };
}

/**
 * Create empty data structure
 * Used when backend returns error or null
 */
function createEmptyData(): ErrorRateData {
  return {
    stats: {
      overallErrorRate: 0,
      totalErrors: 0,
      serverErrors5xx: 0,
      clientErrors4xx: 0,
      serverErrorPercent: 0,
      clientErrorPercent: 0,
      errorRateChange: 0,
      totalErrorsChange: 0,
    },
    timeline: [],
    statusDistribution: [],
    typeDistribution: [],
    recentErrors: [],
    endpointErrorRates: [],
    topErrorMessages: [],
    activeAlerts: [],
    lastUpdate: new Date().toLocaleString('id-ID', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    }),
  };
}