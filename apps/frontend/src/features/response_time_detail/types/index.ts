// types/index.ts — ResponseTime module types

export interface ResponseTimeRequest {
  time_range?:  string;  // "24h" | "7d" | "30d"
  search?:      string;  // endpoint, service
  method?:      string;  // "GET" | "POST" | "PUT" | "DELETE" | "PATCH" | ""
  status_code?: string;  // "2xx" | "3xx" | "4xx" | "5xx" | ""
  service?:     string;  // nama service
  latency?:     string;  // "fast" | "normal" | "slow" | "critical" | ""
  page?:        number;
  page_size?:   number;
}

export interface ResponseTimeItem {
  id:         string;
  timestamp:  string;  // full ISO, display hanya HH:MM:SS

  // HTTP fields (sesuai kolom widget)
  endpoint:     string;  // url.path
  method:       HttpMethod;
  status_code:  number;
  status_class: StatusClass; // "2xx" | "3xx" | "4xx" | "5xx"

  // Performance (kolom Latency di widget — color-coded)
  latency_ms:    number;
  latency_label: LatencyLabel; // "fast" | "normal" | "slow" | "critical"

  // Service (kolom Service di widget)
  service:    string;
  server_ip:  string;
  server_port: number;

  // Client (kolom Client IP di widget)
  client_ip:   string;
  client_port: number;

  // Detail (expandable row)
  request_size?:  number;
  response_size?: number;
  user_agent?:    string;
  referrer?:      string;
  protocol?:      string;
  community_id?:  string;
  zeek_uid?:      string;
}

export interface ResponseTimeResponse {
  total:       number;
  page:        number;
  page_size:   number;
  total_pages: number;
  took_ms:     number;
  time_range:  string;
  avg_latency_ms: number;   // avg seluruh result set
  p95_latency_ms: number;   // 95th percentile
  p99_latency_ms: number;   // 99th percentile
  requests:    ResponseTimeItem[];
}

// ─── Type aliases ──────────────────────────────────────────────

export type HttpMethod   = 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH' | 'HEAD' | 'OPTIONS' | string;
export type StatusClass  = '2xx' | '3xx' | '4xx' | '5xx' | 'unknown';
export type LatencyLabel = 'fast' | 'normal' | 'slow' | 'critical';

// ─── UI Options ────────────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'  },
  { value: '30d', label: 'Last 30 days' },
];

export const METHOD_OPTIONS = [
  { value: '',        label: 'All Methods' },
  { value: 'GET',     label: 'GET'         },
  { value: 'POST',    label: 'POST'        },
  { value: 'PUT',     label: 'PUT'         },
  { value: 'DELETE',  label: 'DELETE'      },
  { value: 'PATCH',   label: 'PATCH'       },
];

export const STATUS_OPTIONS = [
  { value: '',    label: 'All Status'  },
  { value: '2xx', label: '2xx Success' },
  { value: '3xx', label: '3xx Redirect'},
  { value: '4xx', label: '4xx Client'  },
  { value: '5xx', label: '5xx Server'  },
];

export const LATENCY_OPTIONS = [
  { value: '',         label: 'All Latency'       },
  { value: 'fast',     label: 'Fast  (<100ms)'    },
  { value: 'normal',   label: 'Normal (100-500ms)'},
  { value: 'slow',     label: 'Slow  (500ms-1s)'  },
  { value: 'critical', label: 'Critical  (>1s)'   },
];

// ─── CSS / color helpers ──────────────────────────────────────

/**
 * Status code badge class — sesuai widget mockup:
 * 2xx → .b-allow (green), 3xx → .b-info (blue),
 * 4xx → .b-high (orange), 5xx → .b-crit (red)
 */
export function getStatusClass(statusCode: number): string {
  if (statusCode >= 200 && statusCode < 300) return 'b-allow';
  if (statusCode >= 300 && statusCode < 400) return 'b-info';
  if (statusCode >= 400 && statusCode < 500) return 'b-high';
  if (statusCode >= 500)                      return 'b-crit';
  return 'b-mon';
}

/**
 * Latency color — sesuai widget mockup:
 * fast → green, normal → yellow, slow/critical → orange/red
 */
export function getLatencyColor(ms: number): string {
  if (ms < 100)  return '#22c55e';   // green
  if (ms < 500)  return '#eab308';   // yellow
  if (ms < 1000) return '#f97316';   // orange
  return '#ef4444';                  // red
}

/** HTTP method → accent color */
export function getMethodColor(method: string): string {
  switch (method.toUpperCase()) {
    case 'GET':     return '#22c55e';
    case 'POST':    return '#3b82f6';
    case 'PUT':     return '#f59e0b';
    case 'DELETE':  return '#ef4444';
    case 'PATCH':   return '#a855f7';
    default:        return '#94a3b8';
  }
}

/** Format latency with unit */
export function formatLatency(ms: number): string {
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)}s`;
  return `${ms % 1 === 0 ? ms : ms.toFixed(0)}ms`;
}

/** Format bytes */
export function formatBytes(b: number): string {
  if (!b || b === 0) return '—';
  if (b < 1024)      return `${b} B`;
  if (b < 1024*1024) return `${(b/1024).toFixed(1)} KB`;
  return `${(b/1024/1024).toFixed(2)} MB`;
}

/** Format HH:MM:SS from ISO timestamp — sesuai widget */
export function formatTimeOnly(ts: string): string {
  if (!ts) return '—';
  try {
    const d = new Date(ts);
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  } catch {
    return ts;
  }
}

/** Full timestamp untuk tooltip / expand */
export function formatTimeFull(ts: string): string {
  if (!ts) return '—';
  try {
    const d = new Date(ts);
    const pad = (n: number) => String(n).padStart(2, '0');
    return (
      `${d.getFullYear()}-${pad(d.getMonth()+1)}-${pad(d.getDate())} ` +
      `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    );
  } catch {
    return ts;
  }
}
