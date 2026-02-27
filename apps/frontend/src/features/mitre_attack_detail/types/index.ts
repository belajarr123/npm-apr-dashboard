// types/index.ts — MITRE ATT&CK module types

// ─── API types ────────────────────────────────────────────────

export interface MitreAttackRequest {
  time_range?: string;  // "24h"|"7d"|"30d"
  tactic_id?:  string;  // filter per tactic
  search?:     string;
  source?:     string;  // "suricata"|"zeek"|""
}

export interface MitreAlertsRequest {
  time_range?:   string;
  technique_id:  string;  // wajib
  page?:         number;
  page_size?:    number;
}

export interface SrcIPBucket { ip: string; count: number; }

export interface SeverityBreakdown {
  critical: number;
  high:     number;
  medium:   number;
  low:      number;
}

export interface TechniqueNode {
  technique_id:    string;
  technique_name:  string;
  count:           number;
  severity_breakdown: SeverityBreakdown;
  sources:         string[];    // ["Suricata","Zeek"]
  top_src_ips:     SrcIPBucket[];
}

export interface TacticNode {
  tactic_id:    string;
  tactic_name:  string;
  total_count:  number;
  techniques:   TechniqueNode[];
}

export interface MitrePoint {
  timestamp:   string;
  count:       number;
  tactic_name?: string;
}

export interface MitreAttackResponse {
  time_range:  string;
  took_ms:     number;
  total_hits:  number;
  tactics:     TacticNode[];
  top_src_ips: SrcIPBucket[];
  timeline:    MitrePoint[];
}

// Alerts drill-down
export interface MitreAlert {
  id:             string;
  timestamp:      string;
  source:         'Suricata' | 'Zeek';
  severity:       number;
  severity_label: SeverityLabel;
  src_ip:         string;
  dest_ip:        string;
  protocol:       string;
  alert_name:     string;
  rule_category:  string;
  tactic_id:      string;
  tactic_name:    string;
  technique_id:   string;
  technique_name: string;
  action?:        string;
  community_id?:  string;
  src_country?:   string;
}

export interface MitreAlertsResponse {
  technique_id:   string;
  technique_name: string;
  tactic_id:      string;
  tactic_name:    string;
  total:          number;
  page:           number;
  page_size:      number;
  total_pages:    number;
  took_ms:        number;
  alerts:         MitreAlert[];
}

// ─── Type aliases ─────────────────────────────────────────────
export type SeverityLabel = 'critical' | 'high' | 'medium' | 'low' | 'info';

// ─── UI constants ─────────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'  },
  { value: '30d', label: 'Last 30 days' },
];

export const SOURCE_OPTIONS = [
  { value: '',          label: 'All Sources' },
  { value: 'suricata',  label: 'Suricata'    },
  { value: 'zeek',      label: 'Zeek'        },
];

// MITRE ATT&CK kill chain — same order as backend
export const KILL_CHAIN_ORDER: Record<string, number> = {
  'Reconnaissance':       1,
  'Resource Development': 2,
  'Initial Access':       3,
  'Execution':            4,
  'Persistence':          5,
  'Privilege Escalation': 6,
  'Defense Evasion':      7,
  'Credential Access':    8,
  'Discovery':            9,
  'Lateral Movement':     10,
  'Collection':           11,
  'Command And Control':  12,
  'Exfiltration':         13,
  'Impact':               14,
};

// Tactic → color accent (tiap tactic punya warna unik sesuai fasa kill chain)
export const TACTIC_COLOR: Record<string, string> = {
  'Reconnaissance':       '#94a3b8',
  'Resource Development': '#a78bfa',
  'Initial Access':       '#f97316',
  'Execution':            '#ef4444',
  'Persistence':          '#ec4899',
  'Privilege Escalation': '#e879f9',
  'Defense Evasion':      '#8b5cf6',
  'Credential Access':    '#06b6d4',
  'Discovery':            '#3b82f6',
  'Lateral Movement':     '#14b8a6',
  'Collection':           '#22c55e',
  'Command And Control':  '#eab308',
  'Exfiltration':         '#f59e0b',
  'Impact':               '#dc2626',
};

export function getTacticColor(name: string): string {
  return TACTIC_COLOR[name] ?? '#6366f1';
}

// Heat map: count → background opacity/color
export function getHeatColor(count: number, maxCount: number): string {
  if (!count || !maxCount) return 'rgba(255,255,255,0.03)';
  const ratio = Math.min(count / maxCount, 1);
  if (ratio < 0.25)  return 'rgba(239,68,68,0.08)';
  if (ratio < 0.5)   return 'rgba(239,68,68,0.16)';
  if (ratio < 0.75)  return 'rgba(239,68,68,0.28)';
  return 'rgba(239,68,68,0.45)';
}

export function getHeatBorder(count: number, maxCount: number): string {
  if (!count || !maxCount) return 'rgba(255,255,255,0.06)';
  const ratio = Math.min(count / maxCount, 1);
  if (ratio < 0.25)  return 'rgba(239,68,68,0.20)';
  if (ratio < 0.5)   return 'rgba(239,68,68,0.35)';
  if (ratio < 0.75)  return 'rgba(239,68,68,0.50)';
  return 'rgba(239,68,68,0.75)';
}

// Severity CSS classes
export const SEV_CLASS: Record<SeverityLabel, string> = {
  critical: 'b-crit',
  high:     'b-high',
  medium:   'b-med',
  low:      'b-low',
  info:     'b-info',
};

export function getSevClass(label: SeverityLabel): string {
  return SEV_CLASS[label] ?? 'b-info';
}

// Format large numbers: 1500 → 1.5K
export function fmtCount(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000)     return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

export function formatTs(ts: string): string {
  if (!ts) return '—';
  try {
    const d = new Date(ts);
    const p = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${p(d.getMonth()+1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
  } catch { return ts; }
}
