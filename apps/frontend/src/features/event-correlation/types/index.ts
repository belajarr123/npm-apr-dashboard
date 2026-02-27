export interface CorrelationStats {
  correlatedIncidents: number;
  correlatedIncidentsChange: number;
  activeRules: number;
  rulesTriggered: number;
  eventsCorrelated: number;
  correlationPercentage: number;
  accuracyRate: number;
  accuracyImprovement: number;
  lastUpdate: string;
}

export interface CorrelationTimelinePoint {
  timestamp: string;
  critical: number;
  high: number;
  medium: number;
  low: number;
}

export type CorrelationSeverity = 'critical' | 'high' | 'medium' | 'low';
export type CorrelationStatus = 'active' | 'investigating' | 'resolved' | 'false_positive';
export type ConfidenceLevel = 'high' | 'medium' | 'low';

export interface CorrelatedIncident {
  correlationId: string;
  pattern: string;
  severity: CorrelationSeverity;
  eventsCount: number;
  timeSpan: string;
  confidence: number;
  confidenceLevel: ConfidenceLevel;
  status: CorrelationStatus;
  firstSeen: string;
  lastSeen: string;
  attackChain?: AttackChainStep[];
}

export interface AttackChainStep {
  stepNumber: number;
  technique: string;
  description: string;
  timestamp: string;
  relativeTime: string;
  mitreId?: string;
  eventsCount: number;
}

export interface CorrelationRule {
  ruleName: string;
  triggers24h: number;
  successRate: number;
  status: 'active' | 'disabled' | 'testing';
  ruleId: string;
  description?: string;
}

export interface AttackPattern {
  pattern: string;
  count: number;
  percentage: number;
  severity: CorrelationSeverity;
}

export interface SeverityBreakdown {
  severity: CorrelationSeverity;
  count: number;
  percentage: number;
}

export interface ConfidenceDistribution {
  range: string;
  count: number;
  percentage: number;
}

export interface EventCorrelationData {
  stats: CorrelationStats;
  timeline: CorrelationTimelinePoint[];
  incidents: CorrelatedIncident[];
  topRules: CorrelationRule[];
  attackPatterns: AttackPattern[];
  severityBreakdown: SeverityBreakdown[];
  confidenceDistribution: ConfidenceDistribution[];
}

export interface CorrelationFilters {
  severity?: CorrelationSeverity | 'all';
  status?: CorrelationStatus | 'all';
  minConfidence?: number;
  timeRange?: string;
}
