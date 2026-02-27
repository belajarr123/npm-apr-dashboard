export type AnomalyType = 'traffic' | 'behavior' | 'protocol' | 'temporal' | 'volume';
export type SeverityLevel = 'critical' | 'high' | 'medium' | 'low';
export type AnomalyStatus = 'active' | 'investigating' | 'resolved' | 'false_positive';

export interface AnomalyStats {
  activeAnomalies: number;
  newAnomalies: number;
  underInvestigation: number;
  resolved24h: number;
  falsePositives24h: number;
  detectionRate: number;
  totalDetected: number;
  criticalCount: number;
  highCount: number;
}

export interface DetectedAnomaly {
  id: string;
  timestamp: string;
  type: AnomalyType;
  severity: SeverityLevel;
  description: string;
  affectedHost: string;
  affectedPort?: number;
  confidence: number;
  status: AnomalyStatus;
  score: number;
  baseline?: number;
  observed?: number;
  deviationFactor?: number;
  sourceIp?: string;
  destIp?: string;
  protocol?: string;
  eventCount: number;
}

export interface AnomalyTimeline {
  timestamp: string;
  critical: number;
  high: number;
  medium: number;
  low: number;
  total: number;
}

export interface AnomalyTypeCount {
  type: AnomalyType;
  count: number;
  percentage: number;
  critical: number;
  high: number;
}

export interface MLModelMetrics {
  detectionAccuracy: number;
  truePositiveRate: number;
  falsePositiveRate: number;
  precision: number;
  recall: number;
  f1Score: number;
  totalPredictions: number;
  truePositives: number;
  falsePositives: number;
  trueNegatives: number;
  falseNegatives: number;
  lastModelUpdate: string;
}

export interface HostAnomalyCount {
  host: string;
  anomalyCount: number;
  criticalCount: number;
  lastAnomaly: string;
  anomalyTypes: string[];
  riskScore: number;
}

export interface AnomalyData {
  stats: AnomalyStats;
  anomalies: DetectedAnomaly[];
  timeline: AnomalyTimeline[];
  typeDistribution: AnomalyTypeCount[];
  mlMetrics: MLModelMetrics;
  hostAnalysis: HostAnomalyCount[];
  lastUpdate: string;
}

export interface AnomalyFilters {
  timeRange?: string;
  type?: string;
  severity?: string;
  status?: string;
  host?: string;
  minConfidence?: number;
}
