// types/index.ts — CriticalIncidentsDetail module types

export interface CriticalIncidentRequest {
  time_range?: string; // "24h" | "7d" | "30d"
  search?: string;
  severity?: string;   // "p1" | "p2" | "p3" | "p4" | ""
  status?: string;     // "new" | "investigating" | "contained" | "mitigated" | "resolved" | ""
  assigned?: string;   // "assigned" | "unassigned" | ""
  page?: number;
  page_size?: number;
}

export interface CriticalIncident {
  id: string;

  // Incident identifier
  incident_id: string;   // INC-2026-XXXX
  title: string;

  // Timestamps
  created_at: string;
  updated_at?: string;

  // Severity
  severity: number;
  severity_label: SeverityLabel;   // "p1" | "p2" | "p3" | "p4"
  severity_title: string;          // "P1 Critical" | "P2 High" | "P3 Medium" | "P4 Low"

  // Assignment
  assignee_name: string;  // "— Unassigned —" jika kosong
  assignee_id?: string;

  // Duration
  open_since: string;     // "2h 14m"

  // MITRE ATT&CK
  mitre_technique_id?: string;    // "T1021.002"
  mitre_technique_name?: string;
  mitre_tactic_id?: string;
  mitre_tactic_name?: string;

  // Status
  status: IncidentStatus;
  status_label: string;  // "New" | "Investigating" | "Contained" | "Mitigated" | "Resolved"

  // Detail tambahan
  description?: string;
  source?: string;
  affected_ips?: string;
  tags?: string;
}

export interface CriticalIncidentResponse {
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  took_ms: number;
  time_range: string;
  incidents: CriticalIncident[];
}

// ─── Type aliases ─────────────────────────────────────────────

export type SeverityLabel = 'p1' | 'p2' | 'p3' | 'p4';

export type IncidentStatus =
  | 'new'
  | 'investigating'
  | 'contained'
  | 'mitigated'
  | 'resolved'
  | 'closed';

// ─── UI Filter Options ─────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'   },
  { value: '30d', label: 'Last 30 days'  },
];

export const SEVERITY_OPTIONS = [
  { value: '',   label: 'All Severities' },
  { value: 'p1', label: 'P1 Critical'    },
  { value: 'p2', label: 'P2 High'        },
  { value: 'p3', label: 'P3 Medium'      },
  { value: 'p4', label: 'P4 Low'         },
];

export const STATUS_OPTIONS = [
  { value: '',              label: 'All Statuses'  },
  { value: 'new',           label: 'New'           },
  { value: 'investigating', label: 'Investigating' },
  { value: 'contained',     label: 'Contained'     },
  { value: 'mitigated',     label: 'Mitigated'     },
  { value: 'resolved',      label: 'Resolved'      },
];

export const ASSIGNED_OPTIONS = [
  { value: '',           label: 'All'         },
  { value: 'assigned',   label: 'Assigned'    },
  { value: 'unassigned', label: 'Unassigned'  },
];

// ─── CSS class maps (sesuai widget mockup) ────────────────────

// Severity badge → CSS class
// P1 Critical = b-crit, P2 High = b-high, P3 Medium = b-med, P4 Low = b-low
export const SEV_CLASS: Record<SeverityLabel, string> = {
  p1: 'b-crit',
  p2: 'b-high',
  p3: 'b-med',
  p4: 'b-low',
};

// Status badge → CSS class
// New = b-crit, Investigating = b-high, Contained = b-mon, Mitigated = b-allow, Resolved = b-allow
export const STATUS_CLASS: Record<IncidentStatus, string> = {
  new:           'b-crit',
  investigating: 'b-high',
  contained:     'b-mon',
  mitigated:     'b-allow',
  resolved:      'b-allow',
  closed:        'b-info',
};

export function getSevClass(label: SeverityLabel): string {
  return SEV_CLASS[label] ?? 'b-low';
}

export function getStatusClass(status: IncidentStatus): string {
  return STATUS_CLASS[status] ?? 'b-mon';
}
