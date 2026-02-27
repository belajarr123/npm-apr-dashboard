import { ReactNode, useState } from 'react';
import Sidebar from '../components/sidebar/Sidebar';
import Header from '../components/Header';
import './Layout.css';

interface LayoutProps {
  children: ReactNode;
}

export default function Layout({ children }: LayoutProps) {
  const [isSidebarOpen, setIsSidebarOpen] = useState(true);

  const toggleSidebar = () => {
    setIsSidebarOpen(prev => !prev);
  };

  return (
    <>
      {/* Background cyber harus di LUAR app-container */}
      <div className="cyber-bg"></div>

      <div className="app-container">
        <Sidebar isOpen={isSidebarOpen} />
        <main className={`main-content ${isSidebarOpen ? '' : 'sidebar-collapsed'}`}>
          <Header onToggleSidebar={toggleSidebar} isSidebarOpen={isSidebarOpen} />
          <div className="content-area">
            {children}
          </div>
        </main>
      </div>
    </>
  );
}
