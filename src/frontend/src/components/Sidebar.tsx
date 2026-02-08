import React from 'react';
import { NavLink, useLocation } from 'react-router-dom';
import { Button } from "./ui/button";
import { cn } from "../lib/utils";

const Sidebar: React.FC = () => {
    const location = useLocation();

    const menuItems = [
        { name: 'Dashboard', path: '/app/dashboard' },
        { name: 'Generate Short', path: '/app/generate-short' },
        { name: 'Upload & Schedule', path: '/app/upload-schedule' },
        { name: 'Ideas Hub', path: '/app/ideas-hub' },
        { name: 'History', path: '/app/history' },
        { name: 'Integrations', path: '/app/integrations' },
        { name: 'Settings', path: '/app/settings' },
    ];

    return (
        <div className="flex h-full w-60 flex-col border-r bg-muted/40 p-4">
            <h2 className="mb-4 text-xl font-semibold">Menu</h2>
            <nav className="flex flex-col gap-1">
                {menuItems.map((item) => {
                    const isActive = location.pathname === item.path;
                    return (
                        <NavLink
                            key={item.name}
                            to={item.path}
                            className={cn(
                                "justify-start px-3 py-2 text-left",
                                isActive
                                    ? "bg-accent text-accent-foreground"
                                    : "text-muted-foreground hover:bg-accent/50 hover:text-foreground"
                            )}
                        >
                            <Button variant="ghost" size="sm" className="w-full justify-start" asChild>
                                <span>{item.name}</span>
                            </Button>
                        </NavLink>
                    );
                })}
            </nav>
        </div>
    );
};

export default Sidebar; 