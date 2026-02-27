// frontend/records/types/index.ts

export interface FilterCondition {
  logic: 'AND' | 'OR';
  field: string;
  operator: FilterOperator;
  value: string;
}

export type FilterOperator =
  | 'equals'
  | 'not_equals'
  | 'contains'
  | 'starts_with'
  | 'regex'
  | 'exists'
  | 'gt'
  | 'lt';

export const OPERATOR_LABELS: Record<FilterOperator, string> = {
  equals: 'Equals (=)',
  not_equals: 'Not Equals (!=)',
  contains: 'Contains',
  starts_with: 'Starts With',
  regex: 'Regex',
  exists: 'Exists',
  gt: 'Greater Than (>)',
  lt: 'Less Than (<)',
};

export interface RecordsRequest {
  filters: FilterCondition[];
  manual_query?: string;
  time_range: string;
  time_from?: string;
  time_to?: string;
  page: number;
  page_size: number;
  sort_field: string;
  sort_order: 'asc' | 'desc';
}

// Renamed from Record → RecordItem to avoid conflict with TypeScript built-in Record<K,V>
export interface RecordItem {
  id: string;
  timestamp: string;
  log_type: string;
  alert_signature: string;
  alert_signature_id: number;
  alert_category: string;
  alert_action: string;
  alert_severity: number;
  src_ip: string;
  src_port: number;
  dest_ip: string;
  dest_port: number;
  proto: string;
  community_id?: string;
  zeek_uid?: string;
  zeek_log_type?: string;
  flow_bytes_sent?: number;
  flow_bytes_received?: number;
  flow_packets?: number;
  flow_duration_ms?: number;
  src_country?: string;
  src_city?: string;
  src_asn?: string;
  tactic_id?: string;
  tactic_name?: string;
  technique_id?: string;
  technique_name?: string;
  sensor_name?: string;
  sensor_ip?: string;
}

export interface RecordsResponse {
  total: number;
  page: number;
  page_size: number;
  records: RecordItem[];
  took: number;
}

export interface AvailableField {
  key: string;
  label: string;
  category: 'suricata' | 'zeek' | 'network' | 'system';
  type: 'keyword' | 'ip' | 'integer' | 'float' | 'date';
}

export interface AvailableFieldsResponse {
  fields: AvailableField[];
}

export interface ColumnDef {
  key: keyof RecordItem | string;
  label: string;
  active: boolean;
  width?: number;
}

export const SEVERITY_LABEL: Record<number, string> = {
  1: 'critical',
  2: 'high',
  3: 'medium',
  4: 'low',
};

export const TIME_RANGES = [
  { value: '15m', label: 'Last 15 min' },
  { value: '1h', label: 'Last 1 hour' },
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d', label: 'Last 7 days' },
  { value: '30d', label: 'Last 30 days' },
];

export const DEFAULT_COLUMNS: ColumnDef[] = [
  { key: 'timestamp', label: '@timestamp', active: true },
  { key: 'alert_signature', label: 'alert.signature', active: true },
  { key: 'src_ip', label: 'src_ip', active: true },
  { key: 'src_port', label: 'src_port', active: false },
  { key: 'dest_ip', label: 'dest_ip', active: true },
  { key: 'dest_port', label: 'dest_port', active: false },
  { key: 'proto', label: 'proto', active: true },
  { key: 'alert_severity', label: 'severity', active: true },
  { key: 'alert_action', label: 'action', active: true },
  { key: 'alert_category', label: 'category', active: false },
  { key: 'src_country', label: 'src_country', active: false },
  { key: 'tactic_name', label: 'tactic', active: false },
];
