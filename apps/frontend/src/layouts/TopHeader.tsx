import { useState } from 'react';

export function TopHeader() {
  const [searchQuery, setSearchQuery] = useState('');

  return (
    <header className="h-16 bg-cyber-dark border-b border-border-cyber px-6 flex items-center justify-between">
      {/* Left Section - Breadcrumb */}
      <div className="flex items-center gap-2 text-sm">
        <span className="text-accent-cyan">Security</span>
        <span className="text-gray-500">/</span>
        <span className="text-gray-400">Overview</span>
      </div>

      {/* Center Section - Search */}
      <div className="flex-1 max-w-xl mx-8">
        <div className="relative">
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search across all modules... (Ctrl+K)"
            className="input-cyber w-full pl-10"
          />
          <div className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">
            🔍
          </div>
          {searchQuery && (
            <button
              onClick={() => setSearchQuery('')}
              className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 hover:text-gray-300"
            >
              ✕
            </button>
          )}
        </div>
      </div>

      {/* Right Section - Actions & User */}
      <div className="flex items-center gap-4">
        {/* Notifications */}
        <button className="relative p-2 rounded-lg hover:bg-hover-cyan transition-colors group">
          <span className="text-xl">⭐</span>
          <span className="absolute top-1 right-1 w-2 h-2 bg-yellow-400 rounded-full animate-pulse" />
        </button>

        {/* Alerts */}
        <button className="relative p-2 rounded-lg hover:bg-hover-cyan transition-colors group">
          <span className="text-xl">🔔</span>
          <span className="absolute top-1 right-1 w-5 h-5 bg-severity-critical rounded-full text-[10px] font-bold flex items-center justify-center">
            3
          </span>
        </button>

        {/* Messages */}
        <button className="relative p-2 rounded-lg hover:bg-hover-cyan transition-colors">
          <span className="text-xl">💬</span>
        </button>

        {/* Theme Toggle */}
        <button className="p-2 rounded-lg hover:bg-hover-cyan transition-colors">
          <span className="text-xl">🌙</span>
        </button>

        {/* Divider */}
        <div className="w-px h-8 bg-border-cyber" />

        {/* User Profile */}
        <button className="flex items-center gap-3 px-3 py-2 rounded-lg hover:bg-hover-cyan transition-colors">
          <div className="w-8 h-8 rounded-full bg-gradient-cyan flex items-center justify-center">
            <span className="text-sm">👤</span>
          </div>
          <div className="text-left">
            <p className="text-sm font-medium text-gray-200">Admin</p>
            <p className="text-xs text-gray-500">Online</p>
          </div>
        </button>
      </div>
    </header>
  );
}
