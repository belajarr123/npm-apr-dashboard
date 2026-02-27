// api/mitreAttackApi.ts
// Wrapper tipis di atas mitre_attack_detail API.
// Gunakan fungsi ini di mitre-attack (main page).

import { getMitreMatrix } from '../../mitre_attack_detail/api/mitreAttackApi';
import type { MitreAttackRequest, MitreAttackResponse } from '../mitre-attack-types';

/**
 * Fetch MITRE ATT&CK matrix data.
 * - Endpoint: GET /api/mitre-attack?time_range=<tr>
 * - Note: param name adalah `time_range` (underscore), bukan `timeRange`
 */
export async function fetchMitreMatrix(timeRange: string = '7d'): Promise<MitreAttackResponse> {
  return getMitreMatrix({ time_range: timeRange } as MitreAttackRequest);
}
