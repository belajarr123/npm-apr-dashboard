// types/index.ts — EventsHourDetail module types

export interface EventsHourRequest {
  time_range?: string;   // "24h" | "7d" | "30d"
  search?:     string;   // free-text: pipeline name, hour slot, category
  pipeline?:   string;   // "zeek-conn" | "zeek-dns" | "zeek-http" | "zeek-ssl" | "zeek-files" | "zeek-smtp" | "suricata-eve" | ""
  status?:     string;   // "normal" | "slow" | "elevated" | "peak" | ""
  hour_slot?:  string;   // e.g. "16:00-17:00", "" = all hours
  page?:       number;
  page_size?:  number;
}

export interface EventsHourRecord {
  id: string;   // "{pipeline}::{hour_slot_iso}"

  // Time slot
  hour_slot:     string;   // "16:00–17:00"
  hour_slot_iso: string;   // ISO8601

  // Pipeline
  pipeline:       string;   // "zeek-conn"
  pipeline_label: string;   // "Zeek Conn"

  // Volume
  event_count:  number;
  rate_per_sec: number;   // events / 3600

  // Severity
  high_sev_count: number;
  med_sev_count:  number;
  low_sev_count:  number;

  // Health
  dropped_count: number;
  error_count:   number;
  drop_rate:     number;   // %

  // Status
  status:       PipelineStatus;   // "normal" | "slow" | "elevated" | "peak"
  status_label: string;           // "Normal" | "Slow" | "Elevated" | "Peak"

  // Optional
  top_category?: string;
}

export interface EventsHourResponse {
  total:       number;
  page:        number;
  page_size:   number;
  total_pages: number;
  took_ms:     number;
  time_range:  string;
  // Summary
  total_events_this_hour: number;
  total_high_sev:         number;
  total_dropped:          number;
  peak_rate_per_sec:      number;
  records: EventsHourRecord[];
}

// ─── Type aliases ─────────────────────────────────────────────

export type PipelineStatus = 'normal' | 'slow' | 'elevated' | 'peak';

// ─── UI Filter Options ─────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'   },
  { value: '30d', label: 'Last 30 days'  },
];

export const PIPELINE_OPTIONS = [
  { value: '',              label: 'All Pipelines'   },
  { value: 'zeek-conn',     label: 'zeek-conn'       },
  { value: 'zeek-dns',      label: 'zeek-dns'        },
  { value: 'zeek-http',     label: 'zeek-http'       },
  { value: 'zeek-ssl',      label: 'zeek-ssl'        },
  { value: 'zeek-files',    label: 'zeek-files'      },
  { value: 'zeek-smtp',     label: 'zeek-smtp'       },
  { value: 'suricata-eve',  label: 'suricata-eve'    },
];

export const STATUS_OPTIONS = [
  { value: '',         label: 'All Statuses' },
  { value: 'normal',   label: 'Normal'       },
  { value: 'slow',     label: 'Slow'         },
  { value: 'elevated', label: 'Elevated'     },
  { value: 'peak',     label: 'Peak'         },
];

// ─── CSS class maps ────────────────────────────────────────────

// Status → CSS class (sesuai widget mockup)
// Normal = b-allow, Slow = b-med, Elevated = b-high, Peak = b-crit
export const STATUS_CLASS: Record<PipelineStatus, string> = {
  normal:   'b-allow',
  slow:     'b-med',
  elevated: 'b-high',
  peak:     'b-crit',
};

export function getStatusClass(status: PipelineStatus | string): string {
  return STATUS_CLASS[status as PipelineStatus] ?? 'b-mon';
}

// Pipeline → icon
export const PIPELINE_ICON: Record<string, string> = {
  'zeek-conn':    '🔗',
  'zeek-dns':     '🌐',
  'zeek-http':    '📄',
  'zeek-ssl':     '🔒',
  'zeek-files':   '📁',
  'zeek-smtp':    '📧',
  'suricata-eve': '🛡️',
};

export function getPipelineIcon(pipeline: string): string {
  return PIPELINE_ICON[pipeline] ?? '⚙️';
}

// High sev color
export function getHighSevColor(count: number): string {
  if (count > 500) return '#ef4444';
  if (count > 100) return '#f97316';
  if (count > 10)  return '#eab308';
  return '#c8d6e5';
}

// Dropped color
export function getDroppedColor(count: number): string {
  if (count > 50)  return '#ef4444';
  if (count > 0)   return '#eab308';
  return '#c8d6e5';
}

// Rate/sec color — warna merah jika tinggi
export function getRateColor(rate: number, pipeline: string): string {
  const thresholds: Record<string, number> = {
    'zeek-conn':    30,
    'zeek-dns':     25,
    'suricata-eve': 30,
  };
  const th = thresholds[pipeline] ?? 20;
  if (rate >= th)           return '#ef4444';
  if (rate >= th * 0.7)     return '#eab308';
  return '#c8d6e5';
}

export function fmtNumber(n: number): string {
  if (n >= 1e6) return `${(n / 1e6).toFixed(1)}M`;
  if (n >= 1e3) return `${(n / 1e3).toFixed(1)}K`;
  return n.toLocaleString();
}
