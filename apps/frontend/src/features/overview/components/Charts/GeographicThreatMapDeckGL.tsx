import { useState, useMemo, useEffect, useRef } from 'react';
import DeckGL from '@deck.gl/react';
import { ScatterplotLayer, PathLayer } from '@deck.gl/layers';
import { Map } from 'react-map-gl/maplibre';
import type { CountryBucket } from '../../types';
import 'maplibre-gl/dist/maplibre-gl.css';

interface Props {
  data: CountryBucket[];
  /** Total threats dari stats API — dipakai agar angka konsisten dengan StatsCard */
  totalThreats?: number;
}

const INITIAL_VIEW_STATE = {
  longitude: 10,
  latitude: 10,
  zoom: 1.2,
  pitch: 0,
  bearing: 0
};

// JAKARTA DC - SINGLE TARGET
const JAKARTA_TARGET: [number, number] = [106.8456, -6.2088];



// Complete country coordinates (150+ countries)
const COUNTRY_COORDS: Record<string, [number, number]> = {
  'Afghanistan': [67.7099, 33.9391], 'AF': [67.7099, 33.9391],
  'Albania': [20.1683, 41.1533], 'AL': [20.1683, 41.1533],
  'Algeria': [1.6596, 28.0339], 'DZ': [1.6596, 28.0339],
  'Argentina': [-63.6167, -38.4161], 'AR': [-63.6167, -38.4161],
  'Australia': [133.7751, -25.2744], 'AU': [133.7751, -25.2744],
  'Austria': [14.5501, 47.5162], 'AT': [14.5501, 47.5162],
  'Bangladesh': [90.3563, 23.6850], 'BD': [90.3563, 23.6850],
  'Belarus': [27.9534, 53.7098], 'BY': [27.9534, 53.7098],
  'Belgium': [4.4699, 50.5039], 'BE': [4.4699, 50.5039],
  'Bolivia': [-63.5887, -16.2902], 'BO': [-63.5887, -16.2902],
  'Brazil': [-47.9292, -15.7801], 'BR': [-47.9292, -15.7801],
  'Bulgaria': [25.4858, 42.7339], 'BG': [25.4858, 42.7339],
  'Cambodia': [104.9910, 12.5657], 'KH': [104.9910, 12.5657],
  'Canada': [-106.3468, 56.1304], 'CA': [-106.3468, 56.1304],
  'Chile': [-71.5430, -35.6751], 'CL': [-71.5430, -35.6751],
  'China': [116.4074, 39.9042], 'CN': [116.4074, 39.9042],
  'Colombia': [-74.2973, 4.5709], 'CO': [-74.2973, 4.5709],
  'Costa Rica': [-83.7534, 9.7489], 'CR': [-83.7534, 9.7489],
  'Croatia': [15.2000, 45.1000], 'HR': [15.2000, 45.1000],
  'Cuba': [-77.7812, 21.5218], 'CU': [-77.7812, 21.5218],
  'Cyprus': [33.4299, 35.1264], 'CY': [33.4299, 35.1264],
  'Czech Republic': [15.4730, 49.8175], 'CZ': [15.4730, 49.8175],
  'Czechia': [15.4730, 49.8175],
  'Denmark': [9.5018, 56.2639], 'DK': [9.5018, 56.2639],
  'Ecuador': [-78.1834, -1.8312], 'EC': [-78.1834, -1.8312],
  'Egypt': [30.8025, 26.8206], 'EG': [30.8025, 26.8206],
  'Estonia': [25.0136, 58.5953], 'EE': [25.0136, 58.5953],
  'Ethiopia': [40.4897, 9.1450], 'ET': [40.4897, 9.1450],
  'Finland': [25.7482, 61.9241], 'FI': [25.7482, 61.9241],
  'France': [2.3522, 48.8566], 'FR': [2.3522, 48.8566],
  'Germany': [13.4050, 52.5200], 'DE': [13.4050, 52.5200],
  'Ghana': [-1.0232, 7.9465], 'GH': [-1.0232, 7.9465],
  'Greece': [21.8243, 39.0742], 'GR': [21.8243, 39.0742],
  'Hong Kong': [114.1694, 22.3193], 'HK': [114.1694, 22.3193],
  'Hungary': [19.5033, 47.1625], 'HU': [19.5033, 47.1625],
  'Iceland': [-19.0208, 64.9631], 'IS': [-19.0208, 64.9631],
  'India': [77.2090, 28.6139], 'IN': [77.2090, 28.6139],
  'Indonesia': [106.8456, -6.2088], 'ID': [106.8456, -6.2088],
  'Iran': [51.3890, 35.6892], 'IR': [51.3890, 35.6892],
  'Iraq': [43.6793, 33.2232], 'IQ': [43.6793, 33.2232],
  'Ireland': [-6.2603, 53.4129], 'IE': [-6.2603, 53.4129],
  'Israel': [34.8516, 31.0461], 'IL': [34.8516, 31.0461],
  'Italy': [12.5674, 41.8719], 'IT': [12.5674, 41.8719],
  'Japan': [138.2529, 36.2048], 'JP': [138.2529, 36.2048],
  'Jordan': [36.2384, 30.5852], 'JO': [36.2384, 30.5852],
  'Kazakhstan': [66.9237, 48.0196], 'KZ': [66.9237, 48.0196],
  'Kenya': [36.8219, -1.2921], 'KE': [36.8219, -1.2921],
  'Kuwait': [47.4818, 29.3117], 'KW': [47.4818, 29.3117],
  'Latvia': [24.6032, 56.8796], 'LV': [24.6032, 56.8796],
  'Lebanon': [35.8623, 33.8547], 'LB': [35.8623, 33.8547],
  'Libya': [17.2283, 26.3351], 'LY': [17.2283, 26.3351],
  'Lithuania': [25.2799, 55.1694], 'LT': [25.2799, 55.1694],
  'Luxembourg': [6.1296, 49.8153], 'LU': [6.1296, 49.8153],
  'Malaysia': [101.9758, 4.2105], 'MY': [101.9758, 4.2105],
  'Mexico': [-102.5528, 23.6345], 'MX': [-102.5528, 23.6345],
  'Moldova': [28.3699, 47.4116], 'MD': [28.3699, 47.4116],
  'Morocco': [-7.0926, 31.7917], 'MA': [-7.0926, 31.7917],
  'Nepal': [84.1240, 28.3949], 'NP': [84.1240, 28.3949],
  'Netherlands': [5.2913, 52.1326], 'NL': [5.2913, 52.1326],
  'New Zealand': [174.8860, -40.9006], 'NZ': [174.8860, -40.9006],
  'Nigeria': [8.6753, 9.0820], 'NG': [8.6753, 9.0820],
  'North Korea': [127.5101, 40.3399], 'KP': [127.5101, 40.3399],
  'Norway': [8.4689, 60.4720], 'NO': [8.4689, 60.4720],
  'Pakistan': [69.3451, 30.3753], 'PK': [69.3451, 30.3753],
  'Palestine': [35.2332, 31.9522], 'PS': [35.2332, 31.9522],
  'Panama': [-80.7821, 8.5380], 'PA': [-80.7821, 8.5380],
  'Peru': [-75.0152, -9.1900], 'PE': [-75.0152, -9.1900],
  'Philippines': [121.7740, 12.8797], 'PH': [121.7740, 12.8797],
  'Poland': [19.1451, 51.9194], 'PL': [19.1451, 51.9194],
  'Portugal': [-8.2245, 39.3999], 'PT': [-8.2245, 39.3999],
  'Qatar': [51.1839, 25.3548], 'QA': [51.1839, 25.3548],
  'Romania': [24.9668, 45.9432], 'RO': [24.9668, 45.9432],
  'Russia': [37.6173, 55.7558], 'RU': [37.6173, 55.7558],
  'Russian Federation': [37.6173, 55.7558],
  'Saudi Arabia': [45.0792, 23.8859], 'SA': [45.0792, 23.8859],
  'Serbia': [21.0059, 44.0165], 'RS': [21.0059, 44.0165],
  'Singapore': [103.8198, 1.3521], 'SG': [103.8198, 1.3521],
  'Slovakia': [19.6990, 48.6690], 'SK': [19.6990, 48.6690],
  'Slovenia': [14.9955, 46.1512], 'SI': [14.9955, 46.1512],
  'South Africa': [22.9375, -30.5595], 'ZA': [22.9375, -30.5595],
  'South Korea': [127.7669, 35.9078], 'KR': [127.7669, 35.9078],
  'Spain': [-3.7492, 40.4637], 'ES': [-3.7492, 40.4637],
  'Sri Lanka': [80.7718, 7.8731], 'LK': [80.7718, 7.8731],
  'Sweden': [18.6435, 60.1282], 'SE': [18.6435, 60.1282],
  'Switzerland': [8.2275, 46.8182], 'CH': [8.2275, 46.8182],
  'Syria': [38.9968, 34.8021], 'SY': [38.9968, 34.8021],
  'Taiwan': [121.5654, 25.0330], 'TW': [121.5654, 25.0330],
  'Thailand': [100.9925, 15.8700], 'TH': [100.9925, 15.8700],
  'Tunisia': [9.5375, 33.8869], 'TN': [9.5375, 33.8869],
  'Turkey': [35.2433, 38.9637], 'TR': [35.2433, 38.9637],
  'Ukraine': [31.1656, 48.3794], 'UA': [31.1656, 48.3794],
  'United Arab Emirates': [53.8478, 23.4241], 'AE': [53.8478, 23.4241],
  'UAE': [53.8478, 23.4241],
  'United Kingdom': [-0.1278, 51.5074], 'GB': [-0.1278, 51.5074],
  'UK': [-0.1278, 51.5074],
  'United States': [-95.7129, 37.0902], 'US': [-95.7129, 37.0902],
  'USA': [-95.7129, 37.0902],
  'Uruguay': [-55.7658, -32.5228], 'UY': [-55.7658, -32.5228],
  'Venezuela': [-66.5897, 6.4238], 'VE': [-66.5897, 6.4238],
  'Vietnam': [108.2772, 14.0583], 'VN': [108.2772, 14.0583],
  'Yemen': [48.5164, 15.5527], 'YE': [48.5164, 15.5527],
  'Armenia': [45.0382, 40.0691], 'AM': [45.0382, 40.0691],
  'Azerbaijan': [47.5769, 40.1431], 'AZ': [47.5769, 40.1431],
  'Bahrain': [50.6370, 26.0667], 'BH': [50.6370, 26.0667],
  'Bosnia and Herzegovina': [17.6791, 43.9159], 'BA': [17.6791, 43.9159],
  'Brunei': [114.7277, 4.5353], 'BN': [114.7277, 4.5353],
  'Georgia': [43.3569, 42.3154], 'GE': [43.3569, 42.3154],
  'Laos': [102.4955, 19.8563], 'LA': [102.4955, 19.8563],
  'Macao': [113.5439, 22.1987], 'MO': [113.5439, 22.1987],
  'Macedonia': [21.7453, 41.6086], 'MK': [21.7453, 41.6086],
  'Malta': [14.3754, 35.9375], 'MT': [14.3754, 35.9375],
  'Mongolia': [106.9057, 46.8625], 'MN': [106.9057, 46.8625],
  'Montenegro': [19.3744, 42.7087], 'ME': [19.3744, 42.7087],
  'Myanmar': [95.9560, 21.9162], 'MM': [95.9560, 21.9162],
  'Oman': [55.9754, 21.4735], 'OM': [55.9754, 21.4735],
  'Paraguay': [-58.4438, -23.4425], 'PY': [-58.4438, -23.4425],
};

interface SourcePoint {
  name: string;
  position: [number, number];
  threats: number;
  path: [number, number, number][];
}

interface Particle {
  path: [number, number, number][];
  offset: number;
  speed: number;
  intensity: number;
}

function getArcPoints(start: [number, number], end: [number, number], numPoints = 100): [number, number, number][] {
  const points: [number, number, number][] = [];

  // Interpolasi linear 2D — sama persis dengan PathLayer agar dot mengikuti garis
  for (let i = 0; i <= numPoints; i++) {
    const t = i / numPoints;
    const lon = start[0] + (end[0] - start[0]) * t;
    const lat = start[1] + (end[1] - start[1]) * t;
    points.push([lon, lat, 0]);
  }

  return points;
}

export function GeographicThreatMapDeckGL({ data, totalThreats: totalThreatsProp }: Props) {
  const [hoverInfo, setHoverInfo] = useState<any>(null);
  const [animationFrame, setAnimationFrame] = useState(0);
  const animationRef = useRef<number>();

  const sources: SourcePoint[] = useMemo(() => {
    if (!data || data.length === 0) return [];
    
    return data
      .map((country): SourcePoint | null => {
        // Skip Indonesia itself (target)
        if (country.key.toUpperCase() === 'ID' || 
            country.key.toLowerCase() === 'indonesia') {
          return null;
        }

        const key = country.key.toUpperCase();
        let coords: [number, number] | undefined = COUNTRY_COORDS[key] || COUNTRY_COORDS[country.key];
        
        if (!coords) {
          const matchKey = Object.keys(COUNTRY_COORDS).find(k => 
            k.toLowerCase().includes(country.key.toLowerCase()) ||
            country.key.toLowerCase().includes(k.toLowerCase())
          );
          coords = matchKey ? COUNTRY_COORDS[matchKey] : undefined;
        }

        if (!coords) return null;

        return {
          name: country.key,
          position: coords,
          threats: country.docCount,
          path: getArcPoints(coords, JAKARTA_TARGET, 100),
        };
      })
      .filter((item): item is SourcePoint => item !== null)
      .slice(0, 20);
  }, [data]);

  // Gunakan totalThreats dari stats API jika tersedia (konsisten dengan StatsCard).
  // Fallback ke sum docCount hanya jika prop tidak diberikan.
  // Root cause perbedaan: docCount = AlertCount + ZeekTrafficCount, sedangkan
  // stats.TotalThreats = suricataAlerts + zeekAlerts (tanpa zeek traffic biasa).
  const totalThreats = totalThreatsProp ?? data.reduce((sum, item) => sum + item.docCount, 0);

  const maxThreats = useMemo(() => 
    Math.max(...sources.map(s => s.threats), 1)
  , [sources]);

  const particles = useMemo(() => {
    if (sources.length === 0) return [];
    
    const allParticles: Particle[] = [];
    
    sources.forEach(source => {
      // Reuse the same pre-computed path stored on source
      const arcPath = source.path;
      const numParticles = Math.ceil((source.threats / maxThreats) * 8) + 2;
      
      for (let i = 0; i < numParticles; i++) {
        allParticles.push({
          path: arcPath,
          offset: (i / numParticles) * arcPath.length,
          speed: 0.5 + (source.threats / maxThreats) * 1.5,
          intensity: source.threats / maxThreats
        });
      }
    });
    
    return allParticles;
  }, [sources, maxThreats]);

  useEffect(() => {
    if (sources.length === 0) return;
    
    const animate = () => {
      setAnimationFrame(prev => prev + 1);
      animationRef.current = requestAnimationFrame(animate);
    };
    
    animationRef.current = requestAnimationFrame(animate);
    
    return () => {
      if (animationRef.current) {
        cancelAnimationFrame(animationRef.current);
      }
    };
  }, [sources.length]);

  const particlePositions = useMemo(() => {
    if (particles.length === 0) return [];

    const dots: { position: [number, number, number]; intensity: number; alpha: number }[] = [];

    particles.forEach(p => {
      const pathLen = p.path.length;
      const headIdx = Math.floor((p.offset + animationFrame * p.speed) % pathLen);

      // Head dot — full opacity, largest
      dots.push({ position: p.path[headIdx], intensity: p.intensity, alpha: 1.0 });

      // Trail dots — only show if they don't wrap (stay behind head, not teleport to other end)
      const trailSteps = [5, 10, 16, 24];
      const trailAlphas = [0.65, 0.4, 0.22, 0.09];
      trailSteps.forEach((step, i) => {
        const trailIdx = headIdx - step;
        if (trailIdx < 0) return; // skip: would wrap to Jakarta end, causing visual glitch
        dots.push({ position: p.path[trailIdx], intensity: p.intensity, alpha: trailAlphas[i] });
      });
    });

    return dots;
  }, [particles, animationFrame]);

  if (!data || data.length === 0) {
    return (
      <div className="card" style={{ padding: '1.5rem', background: 'linear-gradient(135deg, #0a0e14 0%, #141821 100%)' }}>
        <h3 style={{ 
          fontFamily: 'var(--font-sans)', 
          fontSize: '1.1rem', 
          fontWeight: 600,
          color: '#e5e7eb',
          marginBottom: '1rem'
        }}>
          Geographic Threat Distribution
        </h3>
        <div style={{
          padding: '4rem 2rem',
          textAlign: 'center',
          color: '#9ca3af',
          fontFamily: 'var(--font-mono)',
          fontSize: '0.9rem'
        }}>
          <div style={{ fontSize: '3rem', marginBottom: '1rem', opacity: 0.3 }}>🗺️</div>
          <div>No threat data available</div>
          <div style={{ fontSize: '0.8rem', marginTop: '0.5rem', color: '#6b7280' }}>
            Waiting for data from OpenSearch...
          </div>
        </div>
      </div>
    );
  }

  const layers = [
    // ── Static lines: source → Jakarta ────────────────────────────────────────
    new PathLayer({
      id: 'threat-lines',
      data: sources,
      getPath: (d: SourcePoint) => d.path, // same interpolated points as particles
      getColor: (d: SourcePoint) => {
        const i = d.threats / maxThreats;
        // High threat = merah lebih terang, low = oranye redup
        return i > 0.7
          ? [255, 60, 60, 90]
          : i > 0.4
          ? [255, 120, 60, 70]
          : [255, 160, 80, 50];
      },
      getWidth: (d: SourcePoint) => {
        const i = d.threats / maxThreats;
        return i > 0.7 ? 2 : 1;
      },
      widthMinPixels: 1,
      widthMaxPixels: 2,
    }),

    // ── Animated particle dots + trail ──────────────────────────────────────
    new ScatterplotLayer({
      id: 'particles',
      data: particlePositions,
      getPosition: (d: any) => d.position,
      getFillColor: (d: any) => {
        const i = d.intensity;
        const a = Math.round(d.alpha * 255);
        return i > 0.7
          ? [255, 200, 40, a]
          : i > 0.4
          ? [255, 170, 50, a]
          : [255, 140, 60, a];
      },
      getRadius: (d: any) => {
        const base = 20000 + d.intensity * 80000;
        const minPixelScale = d.alpha > 0.9 ? 5 : d.alpha > 0.6 ? 3 : 2;
        return base * (0.4 + d.alpha * 0.6) * (minPixelScale / 5);
      },
      radiusMinPixels: 2,
      radiusMaxPixels: 9,
    }),

    // ── Source markers (attacker dots) ────────────────────────────────────────
    new ScatterplotLayer({
      id: 'sources',
      data: sources,
      getPosition: (d: SourcePoint) => d.position,
      getFillColor: (d: SourcePoint) => {
        const i = d.threats / maxThreats;
        return i > 0.7 ? [255, 30, 50, 230] :
               i > 0.4 ? [255, 80, 60, 210] : [255, 120, 80, 190];
      },
      getRadius: (d: SourcePoint) => 50000 + ((d.threats / maxThreats) * 300000),
      radiusMinPixels: 6,
      radiusMaxPixels: 30,
      pickable: true,
      onHover: (info: any) => setHoverInfo(info.object ? { ...info, type: 'source' } : null)
    }),

    // ── Jakarta glow ──────────────────────────────────────────────────────────
    new ScatterplotLayer({
      id: 'target-glow',
      data: [{ position: JAKARTA_TARGET }],
      getPosition: (d: any) => d.position,
      getFillColor: [0, 255, 150, 60],
      getRadius: 600000,
      radiusMinPixels: 35,
      radiusMaxPixels: 55
    }),

    // ── Jakarta DC marker ─────────────────────────────────────────────────────
    new ScatterplotLayer({
      id: 'target',
      data: [{ name: 'Jakarta DC', position: JAKARTA_TARGET }],
      getPosition: (d: any) => d.position,
      getFillColor: [0, 255, 150, 255],
      getLineColor: [0, 200, 120, 255],
      getRadius: 300000,
      radiusMinPixels: 18,
      radiusMaxPixels: 40,
      pickable: true,
      stroked: true,
      lineWidthMinPixels: 2,
      onHover: (info: any) => setHoverInfo(info.object ? { ...info, type: 'target' } : null)
    })
  ];

  return (
    <div className="card" style={{ padding: '1.5rem', background: 'linear-gradient(135deg, #0a0e14 0%, #141821 100%)' }}>
      <div style={{ marginBottom: '1rem' }}>
        <h3 style={{ 
          fontFamily: 'var(--font-sans)', 
          fontSize: '1.1rem', 
          fontWeight: 600,
          color: '#e5e7eb',
          margin: 0,
          display: 'flex',
          alignItems: 'center',
          gap: '0.75rem'
        }}>
          Geographic Threat Distribution
          <span style={{ 
            fontSize: '0.65rem', 
            color: '#10b981',
            fontWeight: 500,
            fontFamily: 'var(--font-mono)',
            background: 'rgba(16, 185, 129, 0.1)',
            padding: '0.25rem 0.6rem',
            borderRadius: '12px',
            border: '1px solid rgba(16, 185, 129, 0.3)',
            display: 'flex',
            alignItems: 'center',
            gap: '0.4rem'
          }}>
            <span style={{ 
              width: '6px', 
              height: '6px', 
              background: '#10b981', 
              borderRadius: '50%',
              boxShadow: '0 0 8px #10b981',
              animation: 'pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite'
            }}></span>
            LIVE
          </span>
        </h3>
      </div>

      <div style={{ 
        position: 'relative', 
        height: '480px', 
        borderRadius: '12px', 
        overflow: 'hidden',
        border: '1px solid rgba(100, 116, 139, 0.15)',
        background: '#0a0e14',
        boxShadow: '0 4px 6px -1px rgba(0, 0, 0, 0.3)'
      }}>
        <DeckGL
          initialViewState={INITIAL_VIEW_STATE}
          controller={false}
          layers={layers}
          style={{ width: '100%', height: '100%' }}
        >
          <Map mapStyle="https://basemaps.cartocdn.com/gl/dark-matter-gl-style/style.json" renderWorldCopies={false} />
        </DeckGL>

        {hoverInfo && hoverInfo.object && (
          <div style={{
            position: 'absolute',
            left: hoverInfo.x,
            top: hoverInfo.y,
            background: 'rgba(10, 14, 20, 0.97)',
            color: '#e5e7eb',
            padding: '0.85rem 1.1rem',
            borderRadius: '8px',
            border: '1px solid rgba(100, 116, 139, 0.3)',
            fontSize: '0.875rem',
            fontFamily: 'var(--font-sans)',
            pointerEvents: 'none',
            zIndex: 1000,
            backdropFilter: 'blur(12px)',
            boxShadow: '0 10px 25px -5px rgba(0, 0, 0, 0.5)',
            minWidth: '160px'
          }}>
            <div style={{ fontWeight: 600, marginBottom: '0.4rem', color: '#f9fafb', fontSize: '0.95rem' }}>
              {hoverInfo.type === 'target' ? 'Jakarta DC' : hoverInfo.object.name}
            </div>
            {hoverInfo.object.threats > 0 && (
              <div style={{ 
                color: '#f87171',
                fontSize: '0.8rem',
                fontFamily: 'var(--font-mono)',
                display: 'flex',
                alignItems: 'center',
                gap: '0.4rem'
              }}>
                <span>🚨</span>
                <span style={{ fontWeight: 600 }}>{hoverInfo.object.threats.toLocaleString()}</span>
                <span style={{ color: '#9ca3af' }}>threats</span>
              </div>
            )}
          </div>
        )}

        <div style={{
          position: 'absolute',
          top: '1.25rem',
          right: '1.25rem',
          background: 'rgba(10, 14, 20, 0.92)',
          border: '1px solid rgba(100, 116, 139, 0.2)',
          borderRadius: '10px',
          padding: '1rem 1.15rem',
          fontSize: '0.75rem',
          backdropFilter: 'blur(12px)',
          boxShadow: '0 4px 6px -1px rgba(0, 0, 0, 0.3)',
          minWidth: '160px'
        }}>
          <div style={{ 
            color: '#9ca3af', 
            marginBottom: '0.75rem', 
            fontWeight: 600,
            fontSize: '0.7rem',
            letterSpacing: '0.05em',
            textTransform: 'uppercase'
          }}>
            Threat Map
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
              <div style={{ 
                width: '10px', height: '10px', 
                background: 'linear-gradient(135deg, #ff1e3c, #ff5068)', 
                borderRadius: '50%', boxShadow: '0 0 8px rgba(255, 30, 60, 0.5)'
              }}></div>
              <span style={{ color: '#e5e7eb', fontSize: '0.8rem' }}>Attack Sources</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
              <div style={{ 
                width: '10px', height: '10px', 
                background: 'linear-gradient(135deg, #fbbf24, #f59e0b)', 
                borderRadius: '50%', boxShadow: '0 0 8px rgba(251, 191, 36, 0.5)'
              }}></div>
              <span style={{ color: '#e5e7eb', fontSize: '0.8rem' }}>⚡ Attack Flow</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
              <div style={{ 
                width: '10px', height: '10px', 
                background: 'linear-gradient(135deg, #10b981, #34d399)', 
                borderRadius: '50%', boxShadow: '0 0 8px rgba(16, 185, 129, 0.5)'
              }}></div>
              <span style={{ color: '#e5e7eb', fontSize: '0.8rem' }}>Jakarta DC</span>
            </div>
          </div>
        </div>

        <div style={{
          position: 'absolute',
          bottom: '1.25rem',
          left: '1.25rem',
          background: 'rgba(10, 14, 20, 0.92)',
          border: '1px solid rgba(100, 116, 139, 0.2)',
          borderRadius: '10px',
          padding: '1.15rem 1.4rem',
          backdropFilter: 'blur(12px)',
          minWidth: '210px',
          boxShadow: '0 4px 6px -1px rgba(0, 0, 0, 0.3)'
        }}>
          <div style={{ 
            fontSize: '2.5rem', 
            fontWeight: 700, 
            color: '#f87171',
            fontFamily: 'var(--font-mono)',
            lineHeight: 1,
            marginBottom: '0.4rem',
            textShadow: '0 0 20px rgba(248, 113, 113, 0.3)'
          }}>
            {totalThreats.toLocaleString()}
          </div>
          <div style={{ 
            fontSize: '0.75rem', 
            color: '#9ca3af', 
            marginBottom: '0.85rem',
            fontWeight: 500
          }}>
            Total Threats (24h)
          </div>
          <div style={{ 
            fontSize: '0.9rem', 
            color: '#10b981', 
            fontFamily: 'var(--font-mono)',
            fontWeight: 600,
            display: 'flex',
            alignItems: 'center',
            gap: '0.4rem'
          }}>
            <span style={{ fontSize: '0.75rem' }}>●</span>
            {sources.length} Active Sources
          </div>
        </div>
      </div>

      <div style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        marginTop: '1rem',
        paddingTop: '1rem',
        borderTop: '1px solid rgba(100, 116, 139, 0.15)'
      }}>
        <div style={{ 
          fontFamily: 'var(--font-mono)', 
          fontSize: '0.8rem', 
          color: '#9ca3af',
          display: 'flex',
          alignItems: 'center',
          gap: '0.5rem'
        }}>
          <span style={{ color: '#6b7280' }}>Total Countries:</span>
          <span style={{ color: '#10b981', fontWeight: 700 }}>{data.length}</span>
        </div>
        <div style={{ 
          fontFamily: 'var(--font-mono)', 
          fontSize: '0.8rem', 
          color: '#9ca3af',
          display: 'flex',
          alignItems: 'center',
          gap: '0.5rem'
        }}>
          <span style={{ color: '#6b7280' }}>Top Region:</span>
          <span style={{ color: '#f87171', fontWeight: 700 }}>{data[0]?.key || 'N/A'}</span>
        </div>
      </div>

      <style>{`
        @keyframes pulse {
          0%, 100% { opacity: 1; }
          50% { opacity: .5; }
        }
      `}</style>
    </div>
  );
}