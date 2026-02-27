// types/index.ts — EventCorrelationDetail module types

export interface CorrelationDetailResponse {
  correlation: CorrelationEvent;
  took_ms:     number;
}

export interface CorrelationEvent {
  id:               string;
  correlation_id:   string;   // "CORR-2026-0042"
  title:            string;
  description:      string;
  severity:         Severity;
  status:           CorrelationStatus;
  status_label:     string;
  confidence_score: number;   // 0–100
  confidence_label: string;   // "High" | "Medium" | "Low"
  first_seen:       string;
  last_seen:        string;
  duration:         string;   // "2h 14m"
  created_at:       string;
  assigned_to?:     string;
  assigned_team?:   string;
  total_events:        number;
  affected_hosts_count: number;
  unique_ips_count:    number;
  blocked_count:       number;
  attack_chain:        AttackStep[];
  timeline:            TimelineEvent[];
  hosts:               AffectedHost[];
  events:              CorrelatedEvent[];
  mitre_techniques:    MitreTechnique[];
  score_breakdown:     ScoreComponent[];
  network_context:     NetworkContext;
  recommended_actions: RecommendedAction[];
}

export interface AttackStep {
  step:        number;
  tactic:      string;
  name:        string;
  description: string;
  timestamp:   string;
  color_class: string;   // "s1"..."s7"
}

export interface TimelineEvent {
  timestamp: string;
  text:      string;
  dot_color: DotColor;
  severity:  string;
}

export interface AffectedHost {
  host:          string;
  ip:            string;
  role:          string;   // "Attacker" | "Target" | "Lateral" | "C2"
  event_count:   number;
  status:        string;
  status_label:  string;
  country?:      string;
  country_flag?: string;
}

export interface CorrelatedEvent {
  timestamp:    string;
  src_ip:       string;
  dest_ip:      string;
  signature:    string;
  source:       string;   // "Suricata" | "Zeek"
  severity:     string;
  action:       string;
  action_label: string;
}

export interface MitreTechnique {
  technique_id:   string;   // "T1190"
  technique_name: string;
  tactic_id:      string;
  tactic_name:    string;
  url:            string;
}

export interface ScoreComponent {
  label:      string;
  score:      number;
  max_score:  number;
  percentage: number;
  color:      string;
}

export interface NetworkContext {
  src_country:        string;
  src_country_flag:   string;
  src_asn:            string;
  src_org:            string;
  dest_segment:       string;
  protocol:           string;
  ports_involved:     string[];
  total_bytes_in:     number;
  total_bytes_out:    number;
  bytes_in_label:     string;
  bytes_out_label:    string;
  flow_count:         number;
  is_tor_exit:        boolean;
  is_known_malicious: boolean;
}

export interface RecommendedAction {
  priority:    number;
  action:      string;
  category:    ActionCategory;
  description: string;
  automated:   boolean;
}

// ─── Type aliases ─────────────────────────────────────────────

export type Severity         = 'critical' | 'high' | 'medium' | 'low';
export type CorrelationStatus = 'active' | 'investigating' | 'mitigated' | 'resolved';
export type DotColor          = 'red' | 'orange' | 'yellow' | 'purple' | 'green';
export type ActionCategory    = 'block' | 'isolate' | 'investigate' | 'monitor' | 'patch';

// ─── CSS / color maps ─────────────────────────────────────────

// Severity badge CSS
export const SEVERITY_CLASS: Record<Severity, string> = {
  critical: 'bx-crit',
  high:     'bx-high',
  medium:   'bx-med',
  low:      'bx-mon',
};

export function getSeverityClass(s: string): string {
  return SEVERITY_CLASS[s as Severity] ?? 'bx-mon';
}

// Status badge CSS
export const STATUS_CLASS: Record<CorrelationStatus, string> = {
  active:        'bx-crit',
  investigating: 'bx-inv',
  mitigated:     'bx-mit',
  resolved:      'bx-mon',
};

export function getStatusClass(s: string): string {
  return STATUS_CLASS[s as CorrelationStatus] ?? 'bx-mon';
}

// Action badge CSS
export const ACTION_CLASS: Record<string, string> = {
  blocked:       'bx-blk',
  block:         'bx-blk',
  mitigated:     'bx-mit',
  investigating: 'bx-inv',
  monitoring:    'bx-mon',
  active:        'bx-act',
};

export function getActionClass(a: string): string {
  return ACTION_CLASS[a] ?? ACTION_CLASS[a?.toLowerCase()] ?? 'bx-mon';
}

// Host status badge CSS
export const HOST_STATUS_CLASS: Record<string, string> = {
  blocked:       'bx-blk',
  investigating: 'bx-inv',
  monitoring:    'bx-mon',
  mitigated:     'bx-mit',
};

export function getHostStatusClass(s: string): string {
  return HOST_STATUS_CLASS[s] ?? 'bx-mon';
}

// Attack step border colors matching widget
export const STEP_COLORS: Record<string, string> = {
  s1: '#00ff88',
  s2: '#00ffff',
  s3: '#ffaa00',
  s4: '#ff6600',
  s5: '#ff0066',
  s6: '#aa00ff',
  s7: '#ff00aa',
};

export function getStepColor(colorClass: string): string {
  return STEP_COLORS[colorClass] ?? '#00ffff';
}

// Dot colors for timeline
export const DOT_COLOR_MAP: Record<DotColor, string> = {
  red:    '#ef4444',
  orange: '#f97316',
  yellow: '#eab308',
  purple: '#a855f7',
  green:  '#22c55e',
};

// Recommended action icons
export const ACTION_CATEGORY_ICON: Record<ActionCategory, string> = {
  block:       '🚫',
  isolate:     '🔒',
  investigate: '🔍',
  monitor:     '👁️',
  patch:       '🔧',
};

export function getActionIcon(category: string): string {
  return ACTION_CATEGORY_ICON[category as ActionCategory] ?? '⚡';
}

// Confidence color
export function getConfidenceColor(score: number): string {
  if (score >= 75) return '#00ff88';
  if (score >= 50) return '#ffaa00';
  return '#ef4444';
}
