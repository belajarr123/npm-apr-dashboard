import { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import './Sidebar.css';

interface SubMenuItem {
  label: string;
  path: string;
}

interface MenuItem {
  icon: string;
  label: string;
  path?: string;
  badge?: { text: string; color: string };
  submenu?: SubMenuItem[];
}

interface SidebarProps {
  isOpen?: boolean;
}

export default function Sidebar({ isOpen = true }: SidebarProps) {
  const location = useLocation();
  const [openMenus, setOpenMenus] = useState<Record<string, boolean>>({});

  const toggleSubmenu = (label: string) => {
    setOpenMenus(prev => ({
      ...prev,
      [label]: !prev[label]
    }));
  };

  const securityMenus: MenuItem[] = [
    { icon: '📊', label: 'Overview', path: '/overview' },
    {
      icon: '⚠️',
      label: 'Threats',
      badge: { text: '410K', color: 'red' },
      submenu: [
        { label: 'Active Threats', path: '/threats/active' },
        { label: 'Threat Timeline', path: '/threats/timeline' },
        { label: 'Threat Intelligence', path: '/threats/intelligence' },
        { label: 'MITRE ATT&CK', path: '/threats/mitre' },
      ]
    },
    {
      icon: '📋',
      label: 'Events',
      submenu: [
        { label: 'Event Analysis', path: '/events/analysis' },
        { label: 'Event Correlation', path: '/events/correlation' },
        { label: 'Records', path: '/detection/records' },
      ]
    },
    {
      icon: '🚨',
      label: 'Incidents',
      badge: { text: '23', color: 'orange' },
      submenu: [
        { label: 'Active Incidents', path: '/incidents/active' },
        { label: 'Incident Response', path: '/incidents/response' },
        { label: 'Forensics', path: '/incidents/forensics' },
      ]
    },
    {
      icon: '🔒',
      label: 'Vulnerabilities',
      submenu: [
        { label: 'CVE Database', path: '/vulnerabilities/cve' },
        { label: 'Risk Assessment', path: '/vulnerabilities/risk' },
      ]
    },
    {
      icon: '🎯',
      label: 'IOC Management',
      submenu: [
        { label: 'Threat Feeds', path: '/ioc/feeds' },
        { label: 'IOC Lists', path: '/ioc/lists' },
      ]
    },
  ];

  const performanceMenus: MenuItem[] = [
    { icon: '⚡', label: 'APM Dashboard', path: '/apm-dashboard' },
    {
      icon: '🌐',
      label: 'Network Performance',
      submenu: [
        { label: 'Bandwidth Analysis', path: '/performance/bandwidth' },
        { label: 'Latency Monitor', path: '/performance/latency' },
        { label: 'Packet Loss', path: '/performance/packet-loss' },
      ]
    },
    {
      icon: '📈',
      label: 'Traffic Analysis',
      submenu: [
        { label: 'Flow Analysis', path: '/traffic/flow' },
        { label: 'Top Talkers', path: '/traffic/top-talkers' },
        { label: 'Protocol Distribution', path: '/traffic/protocols' },
      ]
    },
    {
      icon: '💻',
      label: 'Application Performance',
      submenu: [
        { label: 'Response Time', path: '/app-perf/response-time' },
        { label: 'Error Rates', path: '/app-perf/errors' },
        { label: 'Transaction Tracing', path: '/app-perf/tracing' },
      ]
    },
    { icon: '🗄️', label: 'Database Performance', path: '/db-performance' },
    {
      icon: '🖥️',
      label: 'Resource Monitoring',
      submenu: [
        { label: 'CPU Usage', path: '/resources/cpu' },
        { label: 'Memory Stats', path: '/resources/memory' },
        { label: 'Sensor Health', path: '/resources/sensors' },
      ]
    },
  ];

  const networkMenus: MenuItem[] = [
    { icon: '🌐', label: 'Network Overview', path: '/network/overview' },
    {
      icon: '🔍',
      label: 'Asset Discovery',
      submenu: [
        { label: 'Network Mapping', path: '/network/mapping' },
        { label: 'Asset Inventory', path: '/network/inventory' },
      ]
    },
    {
      icon: '🌍',
      label: 'Network Intelligence',
      submenu: [
        { label: 'Geo-Location', path: '/network/geo' },
        { label: 'IP Reputation', path: '/network/reputation' },
        { label: 'Domain Analysis', path: '/network/domains' },
      ]
    },
    {
      icon: '📊',
      label: 'Protocol Analysis',
      submenu: [
        { label: 'HTTP Analysis', path: '/protocol/http' },
        { label: 'DNS Analysis', path: '/protocol/dns' },
        { label: 'TLS/SSL Analysis', path: '/protocol/tls' },
      ]
    },
  ];

  const monitoringMenus: MenuItem[] = [
    {
      icon: '📡',
      label: 'Sensor Management',
      submenu: [
        { label: 'Zeek Sensors', path: '/sensors/zeek' },
        { label: 'Suricata Sensors', path: '/sensors/suricata' },
        { label: 'Agent Health', path: '/sensors/health' },
      ]
    },
    {
      icon: '📥',
      label: 'Data Ingestion',
      submenu: [
        { label: 'Ingestion Rate', path: '/ingestion/rate' },
        { label: 'Processing Lag', path: '/ingestion/lag' },
        { label: 'Storage Metrics', path: '/ingestion/storage' },
      ]
    },
    {
      icon: '🔔',
      label: 'Alerting',
      submenu: [
        { label: 'Alert Configuration', path: '/alerting/config' },
        { label: 'Notification Channels', path: '/alerting/channels' },
        { label: 'Escalation Policies', path: '/alerting/policies' },
      ]
    },
  ];

  const socMenus: MenuItem[] = [
    {
      icon: '📁',
      label: 'Case Management',
      submenu: [
        { label: 'TheHive Cases', path: '/soc/thehive' },
        { label: 'ElastAlert2 Cases', path: '/soc/elastalert' },
      ]
    },
    { icon: '🔄', label: 'Workflow Management', path: '/soc/workflow' },
    { icon: '🎫', label: 'Ticketing Integration', path: '/soc/ticketing' },
    { icon: '🔬', label: 'Investigation Workspace', path: '/soc/investigation' },
  ];

  const configMenus: MenuItem[] = [
    {
      icon: '🔌',
      label: 'Data Sources',
      submenu: [
        { label: 'Log Sources', path: '/config/logs' },
        { label: 'Network Taps', path: '/config/taps' },
        { label: 'SPAN/Mirror Ports', path: '/config/span' },
      ]
    },
    {
      icon: '🔗',
      label: 'Integrations',
      submenu: [
        { label: 'SIEM Connectors', path: '/config/siem' },
        { label: 'Threat Feeds Config', path: '/config/feeds' },
        { label: 'API Management', path: '/config/api' },
      ]
    },
    { icon: '👥', label: 'User Management', path: '/config/users' },
    { icon: '⚙️', label: 'System Settings', path: '/config/settings' },
  ];

  const complianceMenus: MenuItem[] = [
    {
      icon: '📋',
      label: 'Compliance Frameworks',
      submenu: [
        { label: 'PCI-DSS', path: '/compliance/pci' },
        { label: 'ISO 27001', path: '/compliance/iso' },
        { label: 'NIST Framework', path: '/compliance/nist' },
      ]
    },
    {
      icon: '📊',
      label: 'Reporting',
      submenu: [
        { label: 'Scheduled Reports', path: '/reports/scheduled' },
        { label: 'Executive Summary', path: '/reports/executive' },
        { label: 'Audit Logs', path: '/reports/audit' },
      ]
    },
    { icon: '📈', label: 'Metrics & KPIs', path: '/compliance/metrics' },
  ];

  const renderMenuItem = (item: MenuItem) => {
    const hasSubmenu = !!item.submenu;
    const isSubmenuOpen = openMenus[item.label];
    const isActive = item.path === location.pathname;

    if (hasSubmenu) {
      return (
        <div key={item.label} title={!isOpen ? item.label : ''}>
          <div 
            className={`menu-item ${isSubmenuOpen ? 'open' : ''}`}
            onClick={() => toggleSubmenu(item.label)}
          >
            <span className="menu-icon">{item.icon}</span>
            {isOpen && <span className="menu-label">{item.label}</span>}
            {isOpen && item.badge && (
              <span className={`menu-badge ${item.badge.color}`}>
                {item.badge.text}
              </span>
            )}
            {isOpen && <span className="menu-expand">▶</span>}
          </div>
          {isOpen && isSubmenuOpen && item.submenu && (
            <div className="submenu">
              {item.submenu.map(sub => (
                <Link 
                  key={sub.path}
                  to={sub.path} 
                  className="submenu-item"
                >
                  {sub.label}
                </Link>
              ))}
            </div>
          )}
        </div>
      );
    }

    return (
      <Link 
        key={item.path}
        to={item.path!} 
        className={`menu-item ${isActive ? 'active' : ''}`}
        title={!isOpen ? item.label : ''}
      >
        <span className="menu-icon">{item.icon}</span>
        {isOpen && <span className="menu-label">{item.label}</span>}
        {isOpen && item.badge && (
          <span className={`menu-badge ${item.badge.color}`}>
            {item.badge.text}
          </span>
        )}
      </Link>
    );
  };

  return (
    <aside className={`sidebar ${isOpen ? 'open' : 'collapsed'}`}>
      <div className="logo">
        <span className="logo-icon">🛡️</span>
        {isOpen && <span className="logo-text">NDR + APM</span>}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">Security</div>}
        {securityMenus.map(renderMenuItem)}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">Performance</div>}
        {performanceMenus.map(renderMenuItem)}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">Network</div>}
        {networkMenus.map(renderMenuItem)}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">Monitoring</div>}
        {monitoringMenus.map(renderMenuItem)}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">SOC Management</div>}
        {socMenus.map(renderMenuItem)}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">Configuration</div>}
        {configMenus.map(renderMenuItem)}
      </div>

      <div className="menu-section">
        {isOpen && <div className="menu-section-title">Compliance & Reporting</div>}
        {complianceMenus.map(renderMenuItem)}
      </div>
    </aside>
  );
}
