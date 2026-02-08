import React from 'react';
import { Button } from "../components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../components/ui/card";

const LoginPage: React.FC = () => {
    const handleGoogleLogin = () => {
        // TODO: Implement Google Sign-In logic
        console.log('Attempting Google Login...');
        // For now, simulate successful login by navigating to the main app
        window.location.href = '/app'; // Simple redirect for now
    };

    return (
        // Use Tailwind to center the card
        <div className="flex items-center justify-center min-h-screen bg-background">
            <Card className="w-full max-w-sm">
                <CardHeader className="text-center">
                    <CardTitle>Welcome!</CardTitle>
                    <CardDescription>Log in to access the Social Scheduler</CardDescription>
                </CardHeader>
                <CardContent>
                    <Button onClick={handleGoogleLogin} className="w-full">
                        {/* Maybe add Google icon later */}
                        Login with Google
                    </Button>
                </CardContent>
            </Card>
        </div>
    );
};

export default LoginPage; 