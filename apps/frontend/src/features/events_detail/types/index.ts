// types/index.ts — EventsDetail module types

export interface EventsDetailRequest {
  time_range?: string;   // "24h" | "7d" | "30d"
  search?: string;
  severity?: string;     // "critical" | "high" | "medium" | "low" | ""
  source?: string;       // "suricata" | "zeek" | ""
  page?: number;
  page_size?: number;
}

export interface EventDetail {
  id: string;
  timestamp: string;

  // Engine
  source: 'Suricata' | 'Zeek';

  // Event classification
  event_type: string;   // rule.category / zeek log type
  log_type: string;     // alert, dns, http, ssl, conn, files, notice

  // Severity
  severity: number;        // 1–4
  severity_label: SeverityLabel;

  // Network 5-tuple
  src_ip: string;
  src_port: number;
  dest_ip: string;
  dest_port: number;
  protocol: string;   // "TCP/443", "UDP/53"

  // Suricata specific
  alert_signature?: string;
  alert_action?: string;   // detected | blocked | allowed

  // Zeek specific
  community_id?: string;
  zeek_uid?: string;

  // Geo
  src_country?: string;
  src_country_iso?: string;

  // MITRE ATT&CK
  tactic_name?: string;
  technique_name?: string;
}

export type SeverityLabel = 'critical' | 'high' | 'medium' | 'low' | 'info';

export interface EventsDetailResponse {
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  took_ms: number;
  time_range: string;
  events: EventDetail[];
}

// ─── UI helper constants ───────────────────────────────────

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
  { value: 'info',     label: 'Info'           },
];

export const SOURCE_OPTIONS = [
  { value: '',          label: 'All Sources' },
  { value: 'suricata',  label: 'Suricata'    },
  { value: 'zeek',      label: 'Zeek'        },
];

// Severity → CSS class suffix mapping
export const SEV_CLASS: Record<SeverityLabel, string> = {
  critical: 'b-crit',
  high:     'b-high',
  medium:   'b-med',
  low:      'b-low',
  info:     'b-info',
};

// Event type → CSS class mapping (sama dengan widget mockup)
export const EVENT_TYPE_CLASS: Record<string, string> = {
  malware:           'b-mal',
  phishing:          'b-phi',
  ransomware:        'b-ran',
  intrusion:         'b-int',
  dos:               'b-dos',
  'denial-of-service': 'b-dos',
  apt:               'b-apt',
  scan:              'b-scan',
  scanning:          'b-scan',
  exfiltration:      'b-exfil',
  dns:               'b-scan',
  http:              'b-scan',
  ssl:               'b-scan',
  conn:              'b-scan',
  files:             'b-scan',
  notice:            'b-int',
  default:           'b-scan',
};

export function getEventTypeClass(evType: string): string {
  const key = evType.toLowerCase();
  return EVENT_TYPE_CLASS[key] ?? EVENT_TYPE_CLASS['default'];
}

export function getSevClass(label: SeverityLabel): string {
  return SEV_CLASS[label] ?? 'b-info';
}
