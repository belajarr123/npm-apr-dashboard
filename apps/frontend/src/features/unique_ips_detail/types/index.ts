// types/index.ts — UniqueIPsDetail module types

export interface UniqueIPRequest {
  time_range?:      string;  // "24h" | "7d" | "30d"
  search?:          string;  // free-text: IP, country, ASN, org
  classification?:  string;  // "malicious" | "suspicious" | "tor" | "internal" | "safe" | ""
  direction?:       string;  // "src" | "dst" | "both" | ""
  country?:         string;  // ISO-2 code e.g. "CN", "RU", "" = all
  internal_only?:   boolean;
  external_only?:   boolean;
  page?:            number;
  page_size?:       number;
}

export interface UniqueIP {
  id: string;          // = ip_address

  // IP
  ip_address:  string;
  is_internal: boolean;

  // Geo & ASN
  country:      string;   // "China" | "Internal"
  country_iso:  string;   // "CN" | ""
  country_flag: string;   // "🇨🇳" | "🏢"
  asn:          string;   // "AS4134"
  org_name:     string;   // "CHINANET"
  asn_org:      string;   // "AS4134 CHINANET"

  // Traffic stats
  connections:  number;
  bytes_total:  number;
  bytes_sent:   number;
  bytes_recv:   number;
  bytes_label:  string;   // "8.4 GB"

  // Classification
  classification:       Classification;
  classification_label: string;   // "Malicious" | "Tor Exit" | "Suspicious" | "Internal" | "Safe"

  // Threat intel
  threat_category?: string;  // "botnet" | "scanner" | "c2"
  threat_score?:    number;  // 0–100
  is_tor:           boolean;
  is_vpn:           boolean;

  // Timestamps
  first_seen: string;   // "HH:MM:SS"
  last_seen:  string;

  // Additional
  top_ports?:     string;   // "443,80,22"
  top_protocols?: string;   // "tcp,udp"
  hostname?:      string;
}

export interface UniqueIPResponse {
  total:       number;
  page:        number;
  page_size:   number;
  total_pages: number;
  took_ms:     number;
  time_range:  string;
  // Summary breakdown
  total_malicious:  number;
  total_suspicious: number;
  total_tor:        number;
  total_internal:   number;
  total_safe:       number;
  ips: UniqueIP[];
}

// ─── Type aliases ─────────────────────────────────────────────

export type Classification = 'malicious' | 'suspicious' | 'tor' | 'internal' | 'safe';

// ─── UI Filter Options ─────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'   },
  { value: '30d', label: 'Last 30 days'  },
];

export const CLASSIFICATION_OPTIONS = [
  { value: '',           label: 'All Classifications' },
  { value: 'malicious',  label: 'Malicious'           },
  { value: 'suspicious', label: 'Suspicious'          },
  { value: 'tor',        label: 'Tor Exit'            },
  { value: 'internal',   label: 'Internal'            },
  { value: 'safe',       label: 'Safe'                },
];

export const DIRECTION_OPTIONS = [
  { value: '',    label: 'Both Directions' },
  { value: 'src', label: 'Source Only'    },
  { value: 'dst', label: 'Dest Only'      },
];

export const SCOPE_OPTIONS = [
  { value: '',         label: 'All IPs'       },
  { value: 'external', label: 'External Only' },
  { value: 'internal', label: 'Internal Only' },
];

// ─── CSS class maps ────────────────────────────────────────────

// Classification → CSS class (sesuai widget mockup)
// Malicious → b-crit, Tor → b-ran, Suspicious → b-high, Internal → b-allow, Safe → b-low
export const CLASSIFICATION_CLASS: Record<Classification, string> = {
  malicious:  'b-crit',
  suspicious: 'b-high',
  tor:        'b-ran',
  internal:   'b-allow',
  safe:       'b-low',
};

export function getClassificationClass(c: Classification | string): string {
  return CLASSIFICATION_CLASS[c as Classification] ?? 'b-mon';
}

// Summary pill colors per classification
export const CLASSIFICATION_COLOR: Record<Classification, string> = {
  malicious:  '#ef4444',
  suspicious: '#f97316',
  tor:        '#a855f7',
  internal:   '#4ade80',
  safe:       '#22c55e',
};

// ─── Byte formatter (frontend) ────────────────────────────────
export function fmtBytes(b: number): string {
  if (b >= 1e12) return `${(b / 1e12).toFixed(1)} TB`;
  if (b >= 1e9)  return `${(b / 1e9).toFixed(1)} GB`;
  if (b >= 1e6)  return `${(b / 1e6).toFixed(1)} MB`;
  if (b >= 1e3)  return `${(b / 1e3).toFixed(1)} KB`;
  return `${b} B`;
}

export function fmtConnections(n: number): string {
  if (n >= 1e6) return `${(n / 1e6).toFixed(1)}M`;
  if (n >= 1e3) return `${(n / 1e3).toFixed(1)}K`;
  return String(n);
}
