export type TimeRange = '1h' | '6h' | '24h' | '7d' | '30d';

export interface ForensicsStats {
  activeInvestigations: number;
  evidenceCollectedGB: number;
  chainOfCustodyIntact: number;
  pendingAnalysis: number;
  investigationsChange: number;
  evidenceChange: number;
  analysisChange: number;
}

export interface Investigation {
  caseId: string;
  relatedIncident: string;
  type: string;
  investigator: string;
  evidenceItems: string;
  status: string;
  started: string;
  priority: string;
}

export interface Evidence {
  evidenceId: string;
  type: string;
  sizeGb: string;
  hash: string;
  collected: string;
  caseId: string;
  status: string;
}

export interface EvidenceTypeDistribution {
  type: string;
  count: number;
  totalSizeGb: number;
  percentage: number;
}

export interface ForensicTool {
  name: string;
  icon: string;
  description: string;
  activeTasks: number;
  status: string;
}

export interface TimelineEvent {
  time: string;
  event: string;
  detail: string;
  evidenceRef: string;
  type: string;
}

export interface ChainOfCustodyRecord {
  action: string;
  performedBy: string;
  timestamp: string;
  location: string;
  verified: boolean;
}

export interface AnalysisProgress {
  stage: string;
  progress: number;
  status: string;
}

export interface ForensicsData {
  stats: ForensicsStats;
  activeInvestigations: Investigation[];
  evidenceRepository: Evidence[];
  evidenceTypeDistribution: EvidenceTypeDistribution[];
  forensicTools: ForensicTool[];
  timeline: TimelineEvent[];
  chainOfCustody: ChainOfCustodyRecord[];
  analysisProgress: AnalysisProgress[];
  lastUpdate: string;
}

export interface ForensicsFilters {
  timeRange?: TimeRange;
  caseId?: string;
  evidenceId?: string;
}
