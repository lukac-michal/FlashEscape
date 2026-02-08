import React from 'react';
import {
    BrowserRouter as Router,
    Routes,
    Route,
    Navigate,
} from 'react-router-dom';
import LoginPage from './pages/LoginPage';
import MainLayout from './pages/MainLayout';
import DashboardPage from './pages/DashboardPage';
import GenerateShortPage from './pages/GenerateShortPage';
import UploadSchedulePage from './pages/UploadSchedulePage';
import IdeasHubPage from './pages/IdeasHubPage';
import HistoryPage from './pages/HistoryPage';
import IntegrationsPage from './pages/IntegrationsPage';
import SettingsPage from './pages/SettingsPage';
import './App.css'; // Assuming you have some basic CSS

function App() {
    // Basic authentication check placeholder
    // In a real app, this would involve checking tokens, context, etc.
    const isAuthenticated = true; // TODO: Replace with real auth check

    return (
        <Router>
            <Routes>
                <Route path="/login" element={<LoginPage />} />
                <Route
                    path="/app"
                    element={isAuthenticated ? <MainLayout /> : <Navigate to="/login" />}
                >
                    {/* Define nested routes relative to /app */}
                    <Route index element={<Navigate to="dashboard" />} /> {/* Default route within /app */}
                    <Route path="dashboard" element={<DashboardPage />} />
                    <Route path="generate-short" element={<GenerateShortPage />} />
                    <Route path="upload-schedule" element={<UploadSchedulePage />} />
                    <Route path="ideas-hub" element={<IdeasHubPage />} />
                    <Route path="history" element={<HistoryPage />} />
                    <Route path="integrations" element={<IntegrationsPage />} />
                    <Route path="settings" element={<SettingsPage />} />
                </Route>
                {/* Redirect root path to /app if authenticated, else to /login */}
                <Route
                    path="/"
                    element={<Navigate to={isAuthenticated ? '/app' : '/login'} />}
                />
                 {/* Optional: Catch-all route for 404 Not Found */}
                <Route path="*" element={<div>404 Not Found</div>} />
            </Routes>
        </Router>
    );
}

export default App;
