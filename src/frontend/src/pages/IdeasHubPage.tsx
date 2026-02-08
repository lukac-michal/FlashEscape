import React, { useState } from 'react';
import { Button } from "../components/ui/button"; // Import Shadcn Button
import { Textarea } from "../components/ui/textarea"; // Import Shadcn Textarea
import { Input } from "../components/ui/input"; // Import Shadcn Input
import { Label } from "../components/ui/label"; // Import Shadcn Label
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "../components/ui/select"; // Import Shadcn Select
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../components/ui/card"; // Import Shadcn Card

// Define example prompts (these can now simulate the *output* of prompt generation)
const exampleDetailedPrompts = [
    'Ultra-wide cinematic shot of a dusty, dimly lit haunted attic filled with forgotten furniture covered in white sheets, cobwebs hanging thick in the air, moonlight streams through a single grimy window. Subtly hidden amongst the clutter are three small, antique porcelain doll heads peeking out. Photorealistic, volumetric lighting. --ar 16:9',
    'Panoramic view inside a spooky, cluttered attic at night, packed with old trunks, broken toys, and eerie shadows. Barely visible etched onto the side of a wooden rocking horse is the number sequence "739". Gothic horror style, dramatic lighting, wide angle lens effect. --ar 16:9',
    'Cinematic wide shot of a bustling alchemist lab, shelves overflowing with glowing potions and strange ingredients. Hidden behind a bubbling cauldron is a small, intricately carved wooden box, slightly ajar. Steampunk aesthetic, warm lighting. --ar 16:9',
    'Ultra-wide angle view of a vibrant alien jungle on Pandora at night, bioluminescent plants casting an ethereal glow. Five small, camouflaged energy crystals are hidden amongst the exotic flora. Fantasy art style, detailed. --ar 16:9',
    'Expansive view of a futuristic cyberpunk street market under neon lights and pouring rain. A small, almost invisible data chip is taped underneath the counter of a ramen stall. Detailed, Blade Runner aesthetic. --ar 16:9',
];

// Options for dropdowns
const artStyleOptions = [
    "Default", "Photorealistic", "Fantasy Art", "Anime", "Steampunk", "Cyberpunk", "Impressionist", "Cartoonish"
];
const moodOptions = [
    "Default", "Mysterious", "Bustling", "Serene", "Scary", "Cheerful", "Gloomy", "Epic"
];

const IdeasHubPage: React.FC = () => {
    // State for the user's scratchpad notes
    const [scratchpadNotes, setScratchpadNotes] = useState<string>('');
    // State to hold the URL of the generated image for display
    const [generatedImageUrl, setGeneratedImageUrl] = useState<string | null>(null);
    // State for showing text feedback/errors
    const [feedbackMessage, setFeedbackMessage] = useState<string>('Enter details to generate a prompt, or enter/select a prompt to generate an image.');
    // State for loading status (optional, for later)
    const [isLoadingPrompt, setIsLoadingPrompt] = useState<boolean>(false); // Loading state for prompt generation
    const [isLoadingImage, setIsLoadingImage] = useState<boolean>(false); // Loading state for image generation
    // State specifically for the prompt to send to the API
    const [promptToSend, setPromptToSend] = useState<string>('');
    const [themeInput, setThemeInput] = useState<string>(''); // State for the theme input
    // New state for additional options
    const [artStyle, setArtStyle] = useState<string>("Default"); // State holds "Default"
    const [mood, setMood] = useState<string>("Default"); // State holds "Default"

    // --- Handler for Generating Prompt Ideas ---
    const handleGeneratePrompt = async () => {
        if (!themeInput.trim()) {
            setFeedbackMessage('Please enter a theme first.');
            return;
        }

        // Log the selected options (will be sent to backend later)
        console.log('Requesting prompt idea generation with:', { theme: themeInput, style: artStyle, mood: mood });

        setIsLoadingPrompt(true);
        setFeedbackMessage(`Generating prompt idea for theme: "${themeInput}" (Style: ${artStyle}, Mood: ${mood})...`);
        setPromptToSend('');
        setGeneratedImageUrl(null);

        await new Promise(resolve => setTimeout(resolve, 1000)); // Simulate delay

        try {
            // TODO: Replace simulation with actual API call sending theme, artStyle, mood
            // const response = await fetch('/api/generate/prompt', {
            //     method: 'POST',
            //     headers: { 'Content-Type': 'application/json' },
            //     body: JSON.stringify({ theme: themeInput, style: artStyle, mood: mood }), // Send options
            // });
            // if (!response.ok) throw new Error('Failed to fetch prompt idea');
            // const data = await response.json();
            // const generatedPrompt = data.prompt;

            // --- Simulation (doesn't actually use style/mood yet) ---
            const generatedPrompt = exampleDetailedPrompts[Math.floor(Math.random() * exampleDetailedPrompts.length)];
            // In a real scenario, the backend would incorporate style/mood into the generated prompt
            // --- End Simulation ---

            setPromptToSend(generatedPrompt);
            setFeedbackMessage('Prompt idea generated! You can now generate the image.');

        } catch (error: any) {
            console.error('Prompt generation failed:', error);
            setFeedbackMessage(`Failed to generate prompt idea: ${error.message || 'Unknown error'}`);
        } finally {
            setIsLoadingPrompt(false);
        }
    };

    // --- Handler for Generating Image ---
    const handleGenerateImage = async () => {
        if (!promptToSend.trim()) {
            setFeedbackMessage('Please enter or generate a prompt first.');
            return;
        }

        console.log('Requesting image generation from backend...');
        setIsLoadingImage(true);
        setFeedbackMessage('Generating image...');
        setGeneratedImageUrl(null); // Clear previous image

        try {
            const response = await fetch('/api/generate/image', { // Relative path to backend API
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ prompt: promptToSend }),
            });

            if (!response.ok) {
                // Try to get error message from backend response
                let errorMsg = `Error: ${response.status} ${response.statusText}`;
                try {
                    const errorData = await response.json(); // Assuming backend sends JSON error
                    errorMsg = errorData.message || errorData.error || errorMsg;
                } catch (e) {
                    // If response is not JSON, use the status text
                }
                throw new Error(errorMsg);
            }

            const contentType = response.headers.get('Content-Type');
            if (contentType && contentType.startsWith('image/')) {
                const imageBlob = await response.blob();
                const imageUrl = URL.createObjectURL(imageBlob);
                setGeneratedImageUrl(imageUrl);
                setFeedbackMessage('Image generated successfully!');
            } else {
                // Handle unexpected content type (e.g., backend error message not in JSON)
                const textResponse = await response.text();
                throw new Error(`Unexpected response type: ${contentType}. Response: ${textResponse}`);
            }

        } catch (error: any) {
            console.error('Image generation failed:', error);
            setFeedbackMessage(`Failed to generate image: ${error.message || 'Unknown error'}`);
            setGeneratedImageUrl(null);
        } finally {
            setIsLoadingImage(false);
        }
    };

    return (
        // Use Tailwind for overall page layout
        <div className="flex flex-col h-full p-4 md:p-6 gap-4 md:gap-6">
            <h2 className="text-2xl font-semibold">Ideas Hub / Image Generation</h2>
            {/* Use Tailwind grid for columns */}
            <div className="grid md:grid-cols-2 gap-4 md:gap-6 flex-1">
                {/* Left Column: Scratchpad */}
                <Card className="flex flex-col">
                    <CardHeader>
                        <CardTitle>My Scratchpad</CardTitle>
                        <CardDescription>Optional notes (not sent to API)</CardDescription>
                    </CardHeader>
                    <CardContent className="flex-1 flex flex-col">
                         <Label htmlFor="scratchpad" className="sr-only">Scratchpad Notes</Label>
                         <Textarea
                            id="scratchpad"
                            className="flex-1 resize-none" // Allow textarea to grow
                            placeholder="Jot down your ideas, keywords, or notes here..."
                            value={scratchpadNotes}
                            onChange={(e) => setScratchpadNotes(e.target.value)}
                        />
                    </CardContent>
                </Card>

                {/* Right Column: AI Generation */}
                <Card className="flex flex-col">
                     <CardHeader>
                        <CardTitle>AI Generation</CardTitle>
                        <CardDescription>Generate prompt ideas and images</CardDescription>
                     </CardHeader>
                     <CardContent className="space-y-4">
                        {/* --- Step 1: Generate Prompt Idea --- */}
                        <div className="space-y-2">
                            <h4 className="text-lg font-medium">1. Generate Prompt Idea</h4>
                            <Label htmlFor="theme-input">Theme:</Label>
                            <Input
                                id="theme-input"
                                type="text"
                                placeholder="e.g., Haunted attic, Alien jungle"
                                value={themeInput}
                                onChange={(e) => setThemeInput(e.target.value)}
                                disabled={isLoadingPrompt || isLoadingImage}
                            />
                        </div>

                        <div className="grid grid-cols-2 gap-4">
                            <div className="space-y-2">
                                <Label htmlFor="art-style">Art Style:</Label>
                                <Select
                                    value={artStyle}
                                    onValueChange={(value: string) => setArtStyle(value)}
                                    disabled={isLoadingPrompt || isLoadingImage}
                                >
                                    <SelectTrigger id="art-style">
                                        <SelectValue placeholder="Select Art Style" />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {artStyleOptions.map((style) => (
                                            <SelectItem key={style} value={style}>
                                                {style}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="mood">Mood:</Label>
                                <Select
                                    value={mood}
                                    onValueChange={(value: string) => setMood(value)}
                                    disabled={isLoadingPrompt || isLoadingImage}
                                >
                                    <SelectTrigger id="mood">
                                        <SelectValue placeholder="Select Mood" />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {moodOptions.map((m) => (
                                            <SelectItem key={m} value={m}>
                                                {m}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                        </div>

                        <Button
                            className="w-full" // Make button full width
                            onClick={handleGeneratePrompt}
                            disabled={isLoadingPrompt || isLoadingImage || !themeInput.trim()}
                        >
                            {isLoadingPrompt ? 'Generating Prompt...' : 'Generate Prompt Idea'}
                        </Button>

                        {/* --- Step 2: Generate Image --- */}
                        <div className="space-y-2 pt-4 border-t"> {/* Add separator */}
                            <h4 className="text-lg font-medium">2. Generate Image from Prompt</h4>
                            <Label htmlFor="prompt-input">Prompt (Edit or use generated):</Label>
                            <Textarea
                                id="prompt-input"
                                placeholder="Enter prompt for image generation..."
                                value={promptToSend}
                                onChange={(e) => setPromptToSend(e.target.value)}
                                rows={5}
                                disabled={isLoadingPrompt || isLoadingImage}
                            />
                            <Button
                                className="w-full"
                                onClick={handleGenerateImage}
                                disabled={isLoadingImage || isLoadingPrompt || !promptToSend.trim()}
                            >
                                {isLoadingImage ? 'Generating Image...' : 'Generate Image from Prompt'}
                            </Button>
                        </div>

                         {/* Feedback and Image Display */}
                         {/* Simplified feedback display - maybe use Alert component later */}
                         <p className={`mt-4 p-3 rounded-md text-sm ${generatedImageUrl ? 'bg-green-100 text-green-800' : 'bg-blue-100 text-blue-800'}`}>
                            {feedbackMessage}
                        </p>
                         {generatedImageUrl && (
                             <div className="mt-4 border rounded-md overflow-hidden">
                                <img src={generatedImageUrl} alt="Generated by AI" className="w-full h-auto object-contain max-h-64" />
                             </div>
                        )}
                     </CardContent>
                </Card>
            </div>
        </div>
    );
};

export default IdeasHubPage; 