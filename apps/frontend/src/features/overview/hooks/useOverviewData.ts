import { useQuery } from '@tanstack/react-query';
import { getOverviewData } from '../api/overviewApi';

export const overviewKeys = {
  data: ['overview', 'data'] as const,
};

export function useOverviewData() {
  return useQuery({
    queryKey: overviewKeys.data,
    queryFn: getOverviewData,
    select: (api: any) => {
      const d = api.data ?? api;

      // BUG FIX 1: Stats ada di nested object "stats", bukan top-level d
      const s = d.stats ?? {};

      // Helper: baca field dengan fallback ke camelCase dan snake_case.
      // Go model pakai snake_case json tags, tapi production mungkin kirim camelCase.
      // Handle kedua format supaya aman.
      const val = (obj: any, camel: string, snake: string, fallback = 0) =>
        obj[camel] ?? obj[snake] ?? fallback;

      // BUG FIX 3: Normalize bucket arrays
      // Backend Go json tag "count" → b.count
      // Fallback: docCount (camelCase), doc_count (snake_case lama)
      const normBucket = (arr: any[]) =>
        (arr ?? []).map((b: any) => ({
          key: b.key ?? '',
          docCount: b.count ?? b.docCount ?? b.doc_count ?? 0,
        }));

      // Normalize CountryBucket — punya field tambahan dari enrichment cross-engine
      const normCountryBucket = (arr: any[]) =>
        (arr ?? []).map((b: any) => ({
          key: b.key ?? '',
          docCount:    b.count ?? b.docCount ?? b.doc_count ?? 0,
          alertCount:  b.alert_count ?? b.alertCount ?? 0,
          zeekCount:   b.zeek_count ?? b.zeekCount ?? 0,
          totalBytes:  b.total_bytes ?? b.totalBytes ?? 0,
          isConfirmed: b.is_confirmed ?? b.isConfirmed ?? false,
        }));

      // BUG FIX 4: Normalize RecentThreat — source_ip/sourceIp, dest_ip/destIp
      // + field enrichment dari Zeek via community_id join
      const normThreats = (arr: any[]) =>
        (arr ?? []).map((t: any) => ({
          timestamp:  t.timestamp ?? '',
          source:     t.source ?? '',
          alert:      t.alert ?? '',
          category:   t.category ?? '',
          severity:   t.severity ?? '',
          sourceIp:   t.sourceIp ?? t.source_ip ?? '',
          destIp:     t.destIp ?? t.dest_ip ?? '',
          status:     t.status ?? '',
          // MITRE ATT&CK
          tacticId:      t.tactic_id ?? t.tacticId ?? '',
          tacticName:    t.tactic_name ?? t.tacticName ?? '',
          techniqueId:   t.technique_id ?? t.techniqueId ?? '',
          techniqueName: t.technique_name ?? t.techniqueName ?? '',
          // Enrichment dari Zeek flow (via community_id)
          flowBytesSent:     t.flow_bytes_sent ?? t.flowBytesSent ?? 0,
          flowBytesReceived: t.flow_bytes_received ?? t.flowBytesReceived ?? 0,
          flowPackets:       t.flow_packets ?? t.flowPackets ?? 0,
          flowDurationMs:    t.flow_duration_ms ?? t.flowDurationMs ?? 0,
          zeekLogType:       t.zeek_log_type ?? t.zeekLogType ?? '',
          sourceASN:         t.source_asn ?? t.sourceASN ?? '',
        }));

      // Normalize TopTalker — snake_case atau camelCase + field enrichment cross-engine
      const normTalkers = (arr: any[]) =>
        (arr ?? []).map((t: any) => ({
          rank:              t.rank ?? 0,
          ip:                t.ip ?? '',
          country:           t.country ?? '',
          countryISO:        t.country_iso ?? t.countryISO ?? '',
          hostname:          t.hostname ?? '',
          protocol:          t.protocol ?? '',
          connections:       t.connections ?? 0,
          dataSent:          t.dataSent ?? t.data_sent ?? '',
          dataReceived:      t.dataReceived ?? t.data_received ?? '',
          // Enrichment dari Suricata (cross-engine)
          alertCount:        t.alert_count ?? t.alertCount ?? 0,
          // Enrichment dari Zeek (behavioral indicators)
          destPortCount:     t.dest_port_count ?? t.destPortCount ?? 0,
          avgFlowDurationMs: t.avg_flow_duration_ms ?? t.avgFlowDurationMs ?? 0,
          // Risk scoring cross-engine
          riskScore:         t.riskScore ?? t.risk_score ?? 0,
          riskLevel:         t.riskLevel ?? t.risk_level ?? '',
        }));

      return {
        stats: {
          // BUG FIX 1: Baca dari s (= d.stats), bukan dari d langsung
          totalEvents:        val(s, 'totalEvents', 'total_events'),
          totalThreats:       val(s, 'totalThreats', 'total_threats'),
          uniqueIps:          val(s, 'uniqueIps', 'unique_ips'),
          eventsPerHour:      val(s, 'eventsPerHour', 'events_per_hour'),
          // BUG FIX 2: key "critical" → "criticalIncidents" / "critical_incidents"
          criticalIncidents:  val(s, 'criticalIncidents', 'critical_incidents'),
          highIncidents:      val(s, 'highIncidents', 'high_incidents'),
          mediumIncidents:    val(s, 'mediumIncidents', 'medium_incidents'),
          lowIncidents:       val(s, 'lowIncidents', 'low_incidents'),
          blockedIps:         val(s, 'blockedIps', 'blocked_ips'),
          avgResponseTimeMs:  val(s, 'avgResponseTimeMs', 'avg_response_time_ms'),
          networkThroughputGbps: val(s, 'networkThroughput', 'network_throughput') ?? val(s, 'networkThroughputGbps', 'network_throughput_gbps'),
        },
        timeline: d.timeline ?? [],
        // BUG FIX 2: "protocols" → "protocolDistribution" / "protocol_distribution"
        // BUG FIX 2: "recent_threats" → "recentCriticalThreats" / "recent_critical_threats"
        threatCategories:      normBucket(d.threatCategories ?? d.threat_categories),
        protocolDistribution:  normBucket(d.protocolDistribution ?? d.protocol_distribution),
        topCountries:          normCountryBucket(d.topCountries ?? d.top_countries),
        recentCriticalThreats: normThreats(d.recentCriticalThreats ?? d.recent_critical_threats),
        topTalkers:            normTalkers(d.topTalkers ?? d.top_talkers),
      };
    },
    staleTime: 30000,
    refetchInterval: 30000,
  });
}