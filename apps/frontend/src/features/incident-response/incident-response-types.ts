export interface ResponseStats {
  activePlaybooks: number;
  runningPlaybooks: number;
  successRate: number;
  successRateChange: number;
  avgContainmentTime: string;
  containmentImprovement: string;
  escalatedCases: number;
}

export interface WorkflowPhase {
  number: number;
  title: string;
  description: string;
  status: string;
  activeCases: number;
  isActive: boolean;
}

export interface ActivePlaybook {
  playbookName: string;
  incidentId: string;
  phase: string;
  progress: number;
  stepsComplete: number;
  totalSteps: number;
  assignedTo: string;
  timeElapsed: string;
  startedAt: string;
}

export interface QuickAction {
  icon: string;
  title: string;
  description: string;
  actionType: string;
}

export interface PlaybookLibrary {
  name: string;
  category: string;
  usageCount: number;
  lastUsed: string;
}

export interface CommunicationLog {
  time: string;
  user: string;
  message: string;
  entryType: string;
}

export interface EscalationLevel {
  level: string;
  severity: string;
  notify: string;
  timeframe: string;
}

export interface IncidentResponseData {
  stats: ResponseStats;
  workflowPhases: WorkflowPhase[];
  activePlaybooks: ActivePlaybook[];
  quickActions: QuickAction[];
  playbookLibrary: PlaybookLibrary[];
  communicationLog: CommunicationLog[];
  escalationMatrix: EscalationLevel[];
  lastUpdate: string;
}
