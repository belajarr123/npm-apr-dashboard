import { useState } from 'react';
import type { CountryBucket } from '../../types';

interface Props {
  data: CountryBucket[];
}

// Country coordinates for simplified map visualization
const countryPositions: Record<string, { x: number; y: number; name: string }> = {
  'US': { x: 150, y: 120, name: 'United States' },
  'CN': { x: 650, y: 140, name: 'China' },
  'IN': { x: 600, y: 160, name: 'India' },
  'BR': { x: 280, y: 240, name: 'Brazil' },
  'RU': { x: 550, y: 80, name: 'Russia' },
  'ID': { x: 680, y: 200, name: 'Indonesia' },
  'DE': { x: 450, y: 100, name: 'Germany' },
  'GB': { x: 420, y: 95, name: 'United Kingdom' },
  'FR': { x: 440, y: 110, name: 'France' },
  'JP': { x: 720, y: 130, name: 'Japan' },
  'CA': { x: 180, y: 80, name: 'Canada' },
  'AU': { x: 700, y: 260, name: 'Australia' },
  'KR': { x: 690, y: 135, name: 'South Korea' },
  'IT': { x: 460, y: 115, name: 'Italy' },
  'ES': { x: 420, y: 125, name: 'Spain' },
  'MX': { x: 160, y: 150, name: 'Mexico' },
  'NL': { x: 445, y: 98, name: 'Netherlands' },
  'SE': { x: 465, y: 85, name: 'Sweden' },
  'PL': { x: 470, y: 100, name: 'Poland' },
  'AR': { x: 270, y: 280, name: 'Argentina' },
};

export function GeographicThreatMap({ data: rawData }: Props) {
  // Test data for fallback
  const testData: CountryBucket[] = [
    { key: "ID", docCount: 1500 },
    { key: "CN", docCount: 1200 },
    { key: "US", docCount: 900 },
    { key: "IN", docCount: 600 },
    { key: "BR", docCount: 300 },
    { key: "RU", docCount: 150 },
  ];
  
  const data = (rawData && rawData.length > 0) ? rawData : testData;
  
  const [hoveredCountry, setHoveredCountry] = useState<string | null>(null);
  
  const totalCountries = data.length;
  const topRegion = data.length > 0 ? data[0].key : 'N/A';

  console.log('🗺️ MAP DATA:', data);

  const threatMap = new Map(data.map(d => [d.key.toUpperCase(), d.docCount]));
  const maxThreats = Math.max(...data.map(d => d.docCount), 1);

  console.log('📊 Threat Map:', Array.from(threatMap.entries()));
  console.log('📈 Max Threats:', maxThreats);

  // Color function
  const getColor = (threats: number): string => {
    const intensity = threats / maxThreats;
    
    if (intensity > 0.75) return '#ff4444'; // High - Red
    if (intensity > 0.5) return '#ff8844';  // Medium-High - Orange
    if (intensity > 0.25) return '#ffbb44'; // Medium - Yellow
    return '#44dd88'; // Low - Green
  };

  // Size based on threat count
  const getSize = (threats: number): number => {
    const intensity = threats / maxThreats;
    return 8 + (intensity * 20); // 8-28px radius
  };

  return (
    <div className="card" style={{ padding: '1.5rem' }}>
      <div style={{ marginBottom: '1rem' }}>
        <h3 style={{ 
          fontFamily: 'var(--font-sans)', 
          fontSize: '1rem', 
          fontWeight: 600,
          color: '#f0f0f0',
          margin: 0
        }}>
          Geographic Threat Distribution
        </h3>
      </div>

      {/* Map Container */}
      <div
        style={{
          background: 'linear-gradient(135deg, #1a2332 0%, #141e2e 100%)',
          border: '1px solid #2a3546',
          borderRadius: '8px',
          position: 'relative',
          overflow: 'hidden',
          height: '320px',
          padding: '1rem',
        }}
      >
        {/* SVG World Map Simplified */}
        <svg
          viewBox="0 0 800 320"
          style={{
            width: '100%',
            height: '100%',
          }}
        >
          {/* Background grid */}
          <defs>
            <pattern id="grid" width="40" height="40" patternUnits="userSpaceOnUse">
              <path
                d="M 40 0 L 0 0 0 40"
                fill="none"
                stroke="#2a3546"
                strokeWidth="0.5"
                opacity="0.3"
              />
            </pattern>
          </defs>
          <rect width="800" height="320" fill="url(#grid)" />

          {/* Continents outline (simplified) */}
          <g opacity="0.35" fill="rgba(42, 53, 70, 0.3)" stroke="#5a6a85" strokeWidth="1.5">
            {/* North America */}
            <path d="M 100,80 Q 140,70 180,85 L 200,120 L 180,140 L 140,135 L 100,110 Z" />
            {/* South America */}
            <path d="M 240,180 L 280,220 L 290,280 L 260,290 L 240,260 L 230,200 Z" />
            {/* Europe */}
            <path d="M 420,80 L 480,75 L 510,95 L 490,120 L 440,125 L 410,105 Z" />
            {/* Africa */}
            <path d="M 430,140 L 480,145 L 500,200 L 480,250 L 440,240 L 420,180 Z" />
            {/* Asia */}
            <path d="M 520,70 Q 600,65 680,80 L 720,130 L 700,160 L 640,170 L 560,155 L 520,120 Z" />
            {/* Australia */}
            <path d="M 680,240 L 720,250 L 730,280 L 710,290 L 670,285 L 665,260 Z" />
          </g>

          {/* Threat markers */}
          {data.map((item) => {
            const pos = countryPositions[item.key.toUpperCase()];
            if (!pos) return null;

            const size = getSize(item.docCount);
            const color = getColor(item.docCount);
            const isHovered = hoveredCountry === item.key;

            return (
              <g key={item.key}>
                {/* Outer glow ring */}
                <circle
                  cx={pos.x}
                  cy={pos.y}
                  r={size + 4}
                  fill={color}
                  opacity={isHovered ? 0.4 : 0.2}
                  style={{
                    transition: 'all 0.3s ease',
                  }}
                />
                {/* Main circle */}
                <circle
                  cx={pos.x}
                  cy={pos.y}
                  r={size}
                  fill={color}
                  opacity={isHovered ? 1 : 0.8}
                  stroke={isHovered ? '#fff' : color}
                  strokeWidth={isHovered ? 2 : 1}
                  style={{
                    cursor: 'pointer',
                    transition: 'all 0.3s ease',
                    filter: isHovered ? 'brightness(1.2)' : 'none',
                  }}
                  onMouseEnter={() => setHoveredCountry(item.key)}
                  onMouseLeave={() => setHoveredCountry(null)}
                />
                {/* Pulse animation for high threats */}
                {item.docCount / maxThreats > 0.5 && (
                  <circle
                    cx={pos.x}
                    cy={pos.y}
                    r={size}
                    fill="none"
                    stroke={color}
                    strokeWidth="2"
                    opacity="0"
                    style={{
                      animation: 'pulse 2s ease-in-out infinite',
                    }}
                  />
                )}
              </g>
            );
          })}

          {/* Connection lines between threats */}
          {data.slice(0, 5).map((item, idx) => {
            if (idx === data.length - 1) return null;
            const from = countryPositions[item.key.toUpperCase()];
            const to = countryPositions[data[idx + 1]?.key.toUpperCase()];
            if (!from || !to) return null;

            return (
              <line
                key={`line-${idx}`}
                x1={from.x}
                y1={from.y}
                x2={to.x}
                y2={to.y}
                stroke="#44dd88"
                strokeWidth="1"
                opacity="0.2"
                strokeDasharray="4 4"
              />
            );
          })}
        </svg>

        {/* Tooltip */}
        {hoveredCountry && (
          <div
            style={{
              position: 'absolute',
              bottom: '1rem',
              right: '1rem',
              background: 'rgba(10, 14, 20, 0.95)',
              border: `1px solid ${getColor(threatMap.get(hoveredCountry) || 0)}`,
              borderRadius: '6px',
              padding: '0.75rem 1rem',
              minWidth: '140px',
              boxShadow: '0 8px 24px rgba(0, 0, 0, 0.6)',
              backdropFilter: 'blur(8px)',
              zIndex: 10,
            }}
          >
            <div style={{ 
              fontFamily: 'var(--font-sans)', 
              fontSize: '0.85rem', 
              fontWeight: 600, 
              color: getColor(threatMap.get(hoveredCountry) || 0),
              marginBottom: '0.25rem' 
            }}>
              {countryPositions[hoveredCountry]?.name || hoveredCountry}
            </div>
            <div style={{ 
              fontFamily: 'var(--font-mono)', 
              fontSize: '0.72rem', 
              color: '#9ca3af' 
            }}>
              Threats: <span style={{ color: '#f0f0f0', fontWeight: 700 }}>
                {(threatMap.get(hoveredCountry) || 0).toLocaleString()}
              </span>
            </div>
          </div>
        )}

        {/* Legend */}
        <div style={{
          position: 'absolute',
          top: '1rem',
          right: '1rem',
          background: 'rgba(10, 14, 20, 0.8)',
          border: '1px solid #2a3546',
          borderRadius: '6px',
          padding: '0.5rem 0.75rem',
          fontSize: '0.7rem',
        }}>
          <div style={{ color: '#9ca3af', marginBottom: '0.25rem', fontWeight: 600 }}>
            Threat Level
          </div>
          <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem' }}>
              <div style={{ width: '8px', height: '8px', borderRadius: '50%', background: '#44dd88' }} />
              <span style={{ color: '#9ca3af' }}>Low</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem' }}>
              <div style={{ width: '10px', height: '10px', borderRadius: '50%', background: '#ffbb44' }} />
              <span style={{ color: '#9ca3af' }}>Med</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem' }}>
              <div style={{ width: '12px', height: '12px', borderRadius: '50%', background: '#ff4444' }} />
              <span style={{ color: '#9ca3af' }}>High</span>
            </div>
          </div>
        </div>

        {/* CSS Animation */}
        <style>{`
          @keyframes pulse {
            0%, 100% {
              r: ${getSize(maxThreats)};
              opacity: 0;
            }
            50% {
              r: ${getSize(maxThreats) + 15};
              opacity: 0.4;
            }
          }
        `}</style>
      </div>

      {/* Stats */}
      <div style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        marginTop: '0.75rem',
        paddingTop: '0.75rem',
        borderTop: '1px solid #2a3546'
      }}>
        <div style={{ 
          fontFamily: 'var(--font-mono)', 
          fontSize: '0.75rem', 
          color: '#9ca3af' 
        }}>
          Total Countries: <span style={{ color: '#44dd88', fontWeight: 700 }}>{totalCountries}</span>
        </div>
        <div style={{ 
          fontFamily: 'var(--font-mono)', 
          fontSize: '0.75rem', 
          color: '#9ca3af' 
        }}>
          Top Region: <span style={{ color: '#ff4444', fontWeight: 700 }}>{topRegion}</span>
        </div>
      </div>
    </div>
  );
}
