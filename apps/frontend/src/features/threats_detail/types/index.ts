// types/index.ts — ThreatsDetail module types

export interface ThreatDetailRequest {
  time_range?: string;  // "24h" | "7d" | "30d"
  search?: string;
  severity?: string;    // "critical" | "high" | "medium" | "low" | ""
  category?: string;    // "malware" | "phishing" | "ransomware" | "apt" | "dos" | "intrusion" | "exfiltration" | "recon" | ""
  action?: string;      // "blocked" | "quarantined" | "monitored" | "allowed" | ""
  page?: number;
  page_size?: number;
}

export interface ThreatDetail {
  id: string;
  timestamp: string;

  // Threat classification (sesuai badge widget mockup)
  threat_type: ThreatType;      // "Malware","Phishing","Ransomware","APT","DoS","Intrusion","Exfiltration","Recon"
  threat_category: string;      // raw rule.category dari Suricata

  // Severity
  severity: number;
  severity_label: SeverityLabel;

  // Network
  src_ip: string;
  src_port: number;
  dest_ip: string;
  dest_port: number;
  protocol: string;

  // Action (sesuai widget mockup: Blocked, Quarantined, Monitored, Allowed)
  action: ActionLabel;

  // Description = rule.name singkat
  description: string;
  alert_signature: string;    // full rule.name

  // Enrichment
  community_id?: string;
  src_country?: string;
  src_country_iso?: string;
  src_asn?: string;

  // MITRE ATT&CK
  tactic_id?: string;
  tactic_name?: string;
  technique_id?: string;
  technique_name?: string;

  // Flow (Zeek enrichment, opsional)
  flow_bytes_sent?: number;
  flow_bytes_received?: number;
  flow_packets?: number;
}

export interface ThreatDetailResponse {
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  took_ms: number;
  time_range: string;
  threats: ThreatDetail[];
}

// ─── Type aliases ─────────────────────────────────────────────

export type SeverityLabel = 'critical' | 'high' | 'medium' | 'low' | 'info';

export type ThreatType =
  | 'Malware' | 'Phishing' | 'Ransomware' | 'APT'
  | 'DoS' | 'Intrusion' | 'Exfiltration' | 'Recon' | 'Unknown';

export type ActionLabel = 'blocked' | 'quarantined' | 'monitored' | 'allowed' | 'detected';

// ─── UI Options ────────────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'  },
  { value: '30d', label: 'Last 30 days' },
];

export const SEVERITY_OPTIONS = [
  { value: '',         label: 'All Severities' },
  { value: 'critical', label: 'Critical'       },
  { value: 'high',     label: 'High'           },
  { value: 'medium',   label: 'Medium'         },
  { value: 'low',      label: 'Low'            },
];

export const CATEGORY_OPTIONS = [
  { value: '',             label: 'All Categories'  },
  { value: 'malware',      label: 'Malware'         },
  { value: 'phishing',     label: 'Phishing'        },
  { value: 'ransomware',   label: 'Ransomware'      },
  { value: 'apt',          label: 'APT'             },
  { value: 'dos',          label: 'DoS / DDoS'      },
  { value: 'intrusion',    label: 'Intrusion'       },
  { value: 'exfiltration', label: 'Exfiltration'    },
  { value: 'recon',        label: 'Recon'           },
];

export const ACTION_OPTIONS = [
  { value: '',             label: 'All Actions'  },
  { value: 'blocked',      label: 'Blocked'      },
  { value: 'quarantined',  label: 'Quarantined'  },
  { value: 'monitored',    label: 'Monitored'    },
  { value: 'allowed',      label: 'Allowed'      },
];

// ─── CSS class maps (sama dengan widget mockup) ────────────────

export const SEV_CLASS: Record<SeverityLabel, string> = {
  critical: 'b-crit',
  high:     'b-high',
  medium:   'b-med',
  low:      'b-low',
  info:     'b-info',
};

// Threat type → CSS class (sesuai .b-mal, .b-phi, .b-ran, dll di widget)
export const THREAT_TYPE_CLASS: Record<string, string> = {
  Malware:       'b-mal',
  Phishing:      'b-phi',
  Ransomware:    'b-ran',
  Intrusion:     'b-int',
  DoS:           'b-dos',
  APT:           'b-apt',
  Recon:         'b-scan',
  Exfiltration:  'b-exfil',
  Unknown:       'b-mon',
};

// Action → CSS class
export const ACTION_CLASS: Record<ActionLabel, string> = {
  blocked:     'b-block',
  quarantined: 'b-quar',
  monitored:   'b-mon',
  allowed:     'b-allow',
  detected:    'b-mon',
};

export function getThreatTypeClass(type: string): string {
  return THREAT_TYPE_CLASS[type] ?? 'b-mon';
}

export function getSevClass(label: SeverityLabel): string {
  return SEV_CLASS[label] ?? 'b-info';
}

export function getActionClass(action: ActionLabel): string {
  return ACTION_CLASS[action] ?? 'b-mon';
}
