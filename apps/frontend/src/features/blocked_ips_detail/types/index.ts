// types/index.ts — BlockedIPsDetail module types

export interface BlockedIPRequest {
  time_range?:  string;   // "24h" | "7d" | "30d"
  search?:      string;   // free-text: IP, reason, country, ASN
  source?:      string;   // "suricata" | "analyst" | "feed" | ""
  expires?:     string;   // "permanent" | "active" | "expired" | ""
  score_min?:   number;   // minimum threat score 0–100
  country?:     string;   // ISO-2 code, "" = all
  page?:        number;
  page_size?:   number;
}

export interface BlockedIP {
  id: string;

  // IP
  ip_address: string;

  // Geo & ASN
  country:      string;   // "Russia"
  country_iso:  string;   // "RU"
  country_flag: string;   // "🇷🇺"
  asn:          string;   // "AS57043"
  org_name:     string;   // "HOSTKEY"
  asn_org:      string;   // "AS57043 HOSTKEY"

  // Block info
  reason:       string;   // "SSH Brute Force"
  source:       string;   // raw observer.type
  source_label: string;   // "Suricata IPS" | "Analyst" | "Threat Feed"

  // Timestamps
  blocked_at:      string;   // "HH:MM:SS"
  blocked_at_full: string;   // ISO8601
  expires_at?:     string;   // ISO8601, undefined = permanent
  expires_label:   string;   // "Permanent" | "72h" | "Expired"
  is_expired:      boolean;
  is_permanent:    boolean;

  // Threat score
  threat_score:       number;   // 0–100
  threat_score_label: string;   // "98/100"
  threat_score_level: ScoreLevel;  // "critical" | "high" | "medium" | "low"

  // Detail
  rule_id?:         string;
  rule_name?:       string;
  threat_category?: string;
  mitre_technique?: string;
  total_attempts?:  number;
  last_attempt?:    string;
  blocked_port?:    number;
  protocol?:        string;
  analyst_note?:    string;
}

export interface BlockedIPResponse {
  total:       number;
  page:        number;
  page_size:   number;
  total_pages: number;
  took_ms:     number;
  time_range:  string;
  // Summary
  total_permanent: number;
  total_temporary: number;
  total_expired:   number;
  added_today:     number;
  blocked_ips:     BlockedIP[];
}

// ─── Type aliases ─────────────────────────────────────────────

export type ScoreLevel = 'critical' | 'high' | 'medium' | 'low';

// ─── UI Filter Options ─────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'   },
  { value: '30d', label: 'Last 30 days'  },
];

export const SOURCE_OPTIONS = [
  { value: '',          label: 'All Sources'  },
  { value: 'suricata',  label: 'Suricata IPS' },
  { value: 'analyst',   label: 'Analyst'      },
  { value: 'feed',      label: 'Threat Feed'  },
];

export const EXPIRES_OPTIONS = [
  { value: '',          label: 'All'       },
  { value: 'permanent', label: 'Permanent' },
  { value: 'active',    label: 'Active'    },
  { value: 'expired',   label: 'Expired'   },
];

export const SCORE_OPTIONS = [
  { value: 0,   label: 'All Scores'  },
  { value: 50,  label: '≥ 50'        },
  { value: 70,  label: '≥ 70 High'   },
  { value: 90,  label: '≥ 90 Critical' },
];

// ─── CSS / color helpers ───────────────────────────────────────

// Threat score badge CSS class — sesuai widget mockup
// 90–100 = b-crit, 70–89 = b-high, 50–69 = b-med, < 50 = b-low
export const SCORE_CLASS: Record<ScoreLevel, string> = {
  critical: 'b-crit',
  high:     'b-high',
  medium:   'b-med',
  low:      'b-low',
};

export function getScoreClass(level: ScoreLevel): string {
  return SCORE_CLASS[level] ?? 'b-low';
}

// Expiry badge
export function getExpiryClass(ip: BlockedIP): string {
  if (ip.is_expired)  return 'b-mon';
  if (ip.is_permanent) return 'b-block';
  return 'b-quar';
}

// Source badge
export const SOURCE_CLASS: Record<string, string> = {
  'Suricata IPS': 'b-crit',
  'Analyst':      'b-high',
  'Threat Feed':  'b-apt',
  'Firewall':     'b-int',
};

export function getSourceClass(label: string): string {
  return SOURCE_CLASS[label] ?? 'b-mon';
}

// Score color for numeric display
export function getScoreColor(score: number): string {
  if (score >= 90) return '#ef4444';
  if (score >= 70) return '#f97316';
  if (score >= 50) return '#eab308';
  return '#22c55e';
}
