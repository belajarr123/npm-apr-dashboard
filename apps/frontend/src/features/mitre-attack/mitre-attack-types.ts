// mitre-attack-types.ts
// Re-export dari mitre_attack_detail/types agar kedua modul pakai tipe yang sama.
// mitre-attack (main page) dan mitre_attack_detail (detail page) share tipe ini.

export type {
  MitreAttackRequest,
  MitreAlertsRequest,
  MitreAttackResponse,
  MitreAlertsResponse,
  TacticNode,
  TechniqueNode,
  MitreAlert,
  SeverityBreakdown,
  SrcIPBucket,
  MitrePoint,
  SeverityLabel,
} from '../mitre_attack_detail/types';

export {
  TIME_RANGE_OPTIONS,
  SOURCE_OPTIONS,
  KILL_CHAIN_ORDER,
  TACTIC_COLOR,
  getTacticColor,
  getHeatColor,
  getHeatBorder,
  getSevClass,
  SEV_CLASS,
  fmtCount,
  formatTs,
} from '../mitre_attack_detail/types';
