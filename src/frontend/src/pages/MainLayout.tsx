import React from 'react';
import { Outlet } from 'react-router-dom';
import Sidebar from '../components/Sidebar';

const MainLayout: React.FC = () => {
    return (
        // Use Tailwind for the main layout structure
        <div className="flex h-screen w-screen overflow-hidden">
            <Sidebar />
            {/* Main content area with padding and scrolling */}
            <main className="flex-1 overflow-y-auto p-4 md:p-6">
                <Outlet />
            </main>
        </div>
    );
};

export default MainLayout; 