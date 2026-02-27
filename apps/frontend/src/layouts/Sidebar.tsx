import { useState } from 'react';

interface NavItem {
  id: string;
  label: string;
  icon: string;
  badge?: number | string;
  children?: NavItem[];
}

const navigationItems: NavItem[] = [
  {
    id: 'overview',
    label: 'Overview',
    icon: '📊',
    badge: '99+'
  },
  {
    id: 'threats',
    label: 'Threats',
    icon: '🛡️',
    badge: 23,
    children: []
  },
  {
    id: 'events',
    label: 'Events',
    icon: '📝',
    children: []
  },
  {
    id: 'incidents',
    label: 'Incidents',
    icon: '🚨',
    badge: 3
  },
  {
    id: 'vulnerabilities',
    label: 'Vulnerabilities',
    icon: '🔓',
    children: []
  },
  {
    id: 'soc',
    label: 'SOC Management',
    icon: '👥',
    children: []
  }
];

const performanceItems: NavItem[] = [
  {
    id: 'apm',
    label: 'APM Dashboard',
    icon: '📈'
  },
  {
    id: 'network',
    label: 'Network Performance',
    icon: '🌐',
    children: []
  },
  {
    id: 'traffic',
    label: 'Traffic Analysis',
    icon: '📡'
  },
  {
    id: 'application',
    label: 'Application Performance',
    icon: '💻',
    children: []
  },
  {
    id: 'database',
    label: 'Database Performance',
    icon: '🗄️'
  },
  {
    id: 'resource',
    label: 'Resource Monitoring',
    icon: '⚙️',
    children: []
  }
];

export function Sidebar() {
  const [activeItem, setActiveItem] = useState('overview');
  const [expandedItems, setExpandedItems] = useState<string[]>([]);

  const toggleExpand = (id: string) => {
    setExpandedItems(prev =>
      prev.includes(id)
        ? prev.filter(item => item !== id)
        : [...prev, id]
    );
  };

  const renderNavItem = (item: NavItem, level = 0) => {
    const isActive = activeItem === item.id;
    const isExpanded = expandedItems.includes(item.id);
    const hasChildren = item.children && item.children.length > 0;

    return (
      <div key={item.id}>
        <button
          onClick={() => {
            setActiveItem(item.id);
            if (hasChildren) toggleExpand(item.id);
          }}
          className={`
            w-full flex items-center justify-between px-4 py-3 mb-1
            rounded-lg text-sm font-medium
            transition-all duration-200
            ${isActive
              ? 'bg-accent-cyan/10 text-accent-cyan border-l-2 border-accent-cyan'
              : 'text-gray-400 hover:bg-hover-cyan hover:text-gray-200'
            }
            ${level > 0 ? 'ml-4 text-xs' : ''}
          `}
          style={{ paddingLeft: `${1 + level}rem` }}
        >
          <div className="flex items-center gap-3">
            <span className="text-lg">{item.icon}</span>
            <span>{item.label}</span>
          </div>
          
          <div className="flex items-center gap-2">
            {item.badge && (
              <span className={`
                px-2 py-0.5 rounded-full text-xs font-bold
                ${isActive ? 'bg-accent-cyan text-cyber-dark' : 'bg-severity-high/20 text-severity-high'}
              `}>
                {item.badge}
              </span>
            )}
            {hasChildren && (
              <span className="text-xs">
                {isExpanded ? '▼' : '▶'}
              </span>
            )}
          </div>
        </button>
        
        {hasChildren && isExpanded && (
          <div className="ml-2 animate-slide-in-right">
            {item.children!.map(child => renderNavItem(child, level + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <aside className="w-64 h-screen bg-cyber-dark border-r border-border-cyber flex flex-col overflow-hidden">
      {/* Logo/Header */}
      <div className="p-6 border-b border-border-cyber">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-lg bg-gradient-cyan flex items-center justify-center">
            <span className="text-cyber-dark text-xl font-bold">🛡️</span>
          </div>
          <div>
            <h1 className="text-lg font-bold text-accent-cyan gradient-text-cyan">
              NDR + APM
            </h1>
            <p className="text-xs text-gray-400">Security Platform</p>
          </div>
        </div>
      </div>

      {/* Navigation */}
      <nav className="flex-1 overflow-y-auto p-4 space-y-6">
        {/* Security Section */}
        <div>
          <div className="px-4 mb-3">
            <h2 className="text-xs uppercase tracking-wider text-gray-500 font-semibold">
              Security
            </h2>
          </div>
          <div className="space-y-1">
            {navigationItems.map(item => renderNavItem(item))}
          </div>
        </div>

        {/* Performance Section */}
        <div>
          <div className="px-4 mb-3">
            <h2 className="text-xs uppercase tracking-wider text-gray-500 font-semibold">
              Performance
            </h2>
          </div>
          <div className="space-y-1">
            {performanceItems.map(item => renderNavItem(item))}
          </div>
        </div>
      </nav>

      {/* Footer */}
      <div className="p-4 border-t border-border-cyber">
        <div className="flex items-center gap-3 p-3 rounded-lg bg-cyber-bg/50 hover:bg-cyber-bg transition-colors cursor-pointer">
          <div className="w-8 h-8 rounded-full bg-gradient-cyan flex items-center justify-center">
            <span className="text-xs">👤</span>
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium text-gray-200 truncate">Admin</p>
            <p className="text-xs text-gray-500">admin@security.io</p>
          </div>
          <span className="text-gray-400 text-xs">⚙️</span>
        </div>
      </div>
    </aside>
  );
}
