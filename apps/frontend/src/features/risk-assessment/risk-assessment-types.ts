export interface RiskStats {
  criticalRisks: number;
  overallRiskScore: number;
  riskTreatments: number;
  complianceRate: number;
  criticalChange: number;
  riskScoreChange: number;
  activeMitigations: number;
  complianceChange: number;
}

export interface Risk {
  riskId: string;
  description: string;
  category: string;
  likelihood: string;
  impact: string;
  riskScore: number;
  treatment: string;
  status: string;
  owner: string;
  identifiedDate: string;
  lastReviewed: string;
  mitigationPlan: string;
  residualRisk: number;
}

export interface RiskHeatmapCell {
  likelihood: string;
  impact: string;
  count: number;
  riskLevel: string;
  riskScore: number;
}

export interface RiskCategory {
  category: string;
  count: number;
  criticalCount: number;
  highCount: number;
  mediumCount: number;
  lowCount: number;
  averageScore: number;
  percentage: number;
}

export interface RiskTrend {
  date: string;
  criticalCount: number;
  highCount: number;
  mediumCount: number;
  lowCount: number;
  totalCount: number;
  averageScore: number;
}

export interface RiskTreatmentPlan {
  treatment: string;
  riskCount: number;
  completedCount: number;
  inProgressCount: number;
  pendingCount: number;
  completionRate: number;
}

export interface ComplianceMetric {
  framework: string;
  totalControls: number;
  implementedControls: number;
  complianceRate: number;
  gapCount: number;
}

export interface RiskAssessmentData {
  stats: RiskStats;
  topRisks: Risk[];
  riskHeatmap: RiskHeatmapCell[];
  riskCategories: RiskCategory[];
  riskTrends: RiskTrend[];
  treatmentPlans: RiskTreatmentPlan[];
  complianceMetrics: ComplianceMetric[];
  lastUpdate: string;
}
