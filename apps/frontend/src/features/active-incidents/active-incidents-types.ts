export interface IncidentStats {
  criticalIncidents: number;
  underInvestigation: number;
  avgResponseTime: number;
  resolvedToday: number;
  criticalChange: number;
  investigationChange: number;
  responseTimeChange: number;
  successRate: number;
}

export interface IncidentTimeline {
  timestamp: string;
  criticalCount: number;
  highCount: number;
  mediumCount: number;
  totalCount: number;
}

export interface ActiveIncident {
  incidentId: string;
  title: string;
  severity: string;
  category: string;
  assignedTo: string;
  status: string;
  timeOpen: string;
  openedAt: string;
  description: string;
  eventCount: number;
}

export interface IncidentCategory {
  category: string;
  count: number;
  percentage: number;
}

export interface TeamMember {
  name: string;
  activeCases: number;
  resolved24h: number;
  avgResponseTime: string;
}

export interface SLAMetric {
  target: string;
  compliance: number;
  avgResponse: string;
  withinSla: number;
  total: number;
}

export interface SLACompliance {
  severityLevel: string;
  target: string;
  compliance: number;
  avgResponse: string;
  withinSla: number;
  totalIncidents: number;
}

export interface ActiveIncidentData {
  stats: IncidentStats;
  timeline: IncidentTimeline[];
  activeIncidents: ActiveIncident[];
  incidentCategories: IncidentCategory[];
  teamPerformance: TeamMember[];
  slaCompliance: SLACompliance[];
  lastUpdate: string;
}
