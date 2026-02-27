import React from 'react';
import type { EventDeepDive } from '../types';

interface EventDeepDiveProps {
  deepDive: EventDeepDive;
}

const EventDeepDiveAnalysis: React.FC<EventDeepDiveProps> = ({ deepDive }) => {
  return (
    <div className="table-card" style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(0, 255, 255, 0.2)',
      borderRadius: '12px',
      padding: '20px',
      marginBottom: '30px'
    }}>
      <h3 style={{
        fontSize: '1.1rem',
        fontWeight: '600',
        marginBottom: '15px',
        color: '#e8edf4'
      }}>
        🔬 Event Deep Dive Analysis
      </h3>
      
      <div className="analysis-grid" style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))',
        gap: '20px',
        marginTop: '15px'
      }}>
        <div className="analysis-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px',
          textAlign: 'center',
          transition: 'all 0.3s ease',
          cursor: 'pointer'
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.transform = 'translateY(-5px)';
          e.currentTarget.style.boxShadow = '0 8px 25px rgba(0, 255, 255, 0.3)';
          e.currentTarget.style.borderColor = '#00ffff';
        }}
        onMouseLeave={(e) => {
          e.currentTarget.style.transform = 'translateY(0)';
          e.currentTarget.style.boxShadow = 'none';
          e.currentTarget.style.borderColor = 'rgba(0, 255, 255, 0.2)';
        }}
        >
          <div className="analysis-icon" style={{
            fontSize: '3rem',
            marginBottom: '10px'
          }}>
            🕐
          </div>
          <div className="analysis-title" style={{
            fontSize: '0.9rem',
            color: '#8891a3',
            textTransform: 'uppercase',
            letterSpacing: '1px',
            marginBottom: '8px'
          }}>
            Peak Event Hour
          </div>
          <div className="analysis-value" style={{
            fontSize: '1.5rem',
            fontWeight: '700',
            color: '#00ffff',
            fontFamily: "'JetBrains Mono', monospace",
            marginBottom: '8px'
          }}>
            {deepDive.peakHour}
          </div>
          <div className="analysis-desc" style={{
            fontSize: '0.85rem',
            color: '#e8edf4'
          }}>
            {deepDive.peakHourEvents.toLocaleString()} events during peak hour
          </div>
        </div>

        <div className="analysis-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px',
          textAlign: 'center',
          transition: 'all 0.3s ease',
          cursor: 'pointer'
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.transform = 'translateY(-5px)';
          e.currentTarget.style.boxShadow = '0 8px 25px rgba(0, 255, 255, 0.3)';
          e.currentTarget.style.borderColor = '#00ffff';
        }}
        onMouseLeave={(e) => {
          e.currentTarget.style.transform = 'translateY(0)';
          e.currentTarget.style.boxShadow = 'none';
          e.currentTarget.style.borderColor = 'rgba(0, 255, 255, 0.2)';
        }}
        >
          <div className="analysis-icon" style={{
            fontSize: '3rem',
            marginBottom: '10px'
          }}>
            🌍
          </div>
          <div className="analysis-title" style={{
            fontSize: '0.9rem',
            color: '#8891a3',
            textTransform: 'uppercase',
            letterSpacing: '1px',
            marginBottom: '8px'
          }}>
            Top Source Country
          </div>
          <div className="analysis-value" style={{
            fontSize: '1.5rem',
            fontWeight: '700',
            color: '#00ffff',
            fontFamily: "'JetBrains Mono', monospace",
            marginBottom: '8px'
          }}>
            {deepDive.topSourceCountry} ({deepDive.topSourceCountryPercentage.toFixed(1)}%)
          </div>
          <div className="analysis-desc" style={{
            fontSize: '0.85rem',
            color: '#e8edf4'
          }}>
            Followed by {deepDive.secondSourceCountry} ({deepDive.secondSourceCountryPercentage.toFixed(1)}%)
          </div>
        </div>

        <div className="analysis-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px',
          textAlign: 'center',
          transition: 'all 0.3s ease',
          cursor: 'pointer'
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.transform = 'translateY(-5px)';
          e.currentTarget.style.boxShadow = '0 8px 25px rgba(0, 255, 255, 0.3)';
          e.currentTarget.style.borderColor = '#00ffff';
        }}
        onMouseLeave={(e) => {
          e.currentTarget.style.transform = 'translateY(0)';
          e.currentTarget.style.boxShadow = 'none';
          e.currentTarget.style.borderColor = 'rgba(0, 255, 255, 0.2)';
        }}
        >
          <div className="analysis-icon" style={{
            fontSize: '3rem',
            marginBottom: '10px'
          }}>
            🎯
          </div>
          <div className="analysis-title" style={{
            fontSize: '0.9rem',
            color: '#8891a3',
            textTransform: 'uppercase',
            letterSpacing: '1px',
            marginBottom: '8px'
          }}>
            Most Targeted Asset
          </div>
          <div className="analysis-value" style={{
            fontSize: '1.5rem',
            fontWeight: '700',
            color: '#00ffff',
            fontFamily: "'JetBrains Mono', monospace",
            marginBottom: '8px'
          }}>
            {deepDive.mostTargetedAsset}
          </div>
          <div className="analysis-desc" style={{
            fontSize: '0.85rem',
            color: '#e8edf4'
          }}>
            {deepDive.mostTargetedAssetEvents.toLocaleString()} events targeting this host
          </div>
        </div>

        <div className="analysis-card" style={{
          background: 'rgba(20, 30, 60, 0.6)',
          border: '1px solid rgba(0, 255, 255, 0.2)',
          borderRadius: '12px',
          padding: '20px',
          textAlign: 'center',
          transition: 'all 0.3s ease',
          cursor: 'pointer'
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.transform = 'translateY(-5px)';
          e.currentTarget.style.boxShadow = '0 8px 25px rgba(0, 255, 255, 0.3)';
          e.currentTarget.style.borderColor = '#00ffff';
        }}
        onMouseLeave={(e) => {
          e.currentTarget.style.transform = 'translateY(0)';
          e.currentTarget.style.boxShadow = 'none';
          e.currentTarget.style.borderColor = 'rgba(0, 255, 255, 0.2)';
        }}
        >
          <div className="analysis-icon" style={{
            fontSize: '3rem',
            marginBottom: '10px'
          }}>
            ⚡
          </div>
          <div className="analysis-title" style={{
            fontSize: '0.9rem',
            color: '#8891a3',
            textTransform: 'uppercase',
            letterSpacing: '1px',
            marginBottom: '8px'
          }}>
            Avg Response Time
          </div>
          <div className="analysis-value" style={{
            fontSize: '1.5rem',
            fontWeight: '700',
            color: '#00ffff',
            fontFamily: "'JetBrains Mono', monospace",
            marginBottom: '8px'
          }}>
            {deepDive.avgResponseTime.toFixed(1)} seconds
          </div>
          <div className="analysis-desc" style={{
            fontSize: '0.85rem',
            color: '#e8edf4'
          }}>
            Average event processing time
          </div>
        </div>
      </div>
    </div>
  );
};

export default EventDeepDiveAnalysis;
