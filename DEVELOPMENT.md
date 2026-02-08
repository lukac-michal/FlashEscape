# Development Setup & Instructions

This document provides instructions for setting up the development environment, running the application locally, and tips for debugging.

## Setup

**Prerequisites:**

*   [Go](https://go.dev/doc/install) (latest stable version recommended)
*   [Node.js](https://nodejs.org/) (which includes npm) (LTS version recommended)

**Installation:**

1.  **Clone the repository:**
    ```bash
    git clone <your-repository-url>
    cd social-media-scheduler # Or your project's root directory
    ```
2.  **Backend Dependencies (Go):**
    Navigate to the backend directory and tidy the modules (this downloads necessary dependencies defined in `go.mod`).
    ```bash
    cd src/backend
    go mod tidy
    # cd ../.. # Go back to project root (Not needed if next step is frontend)
    ```
3.  **Frontend Dependencies (Node.js):**
    Navigate to the frontend directory and install npm packages.
    ```bash
    cd ../frontend # Assuming you are in src/backend
    # Or from project root: cd src/frontend
    npm install
    # cd ../.. # Go back to project root if desired
    ```

## Running the Application

1.  **Run the Backend (Go):**
    Open a terminal, navigate to the `src/backend` directory, and run the main server program. The server will start, typically on port 8080.
    ```bash
    cd src/backend
    go run cmd/server/main.go
    ```
2.  **Run the Frontend (React):**
    Open a *separate* terminal, navigate to the `src/frontend` directory, and start the React development server. This will usually open the app automatically in your browser on port 3000.
    ```bash
    cd src/frontend
    npm start
    ```

## Debugging

*   **Backend (Go):**
    *   Use Go's standard `log` package or a more structured logging library.
    *   For step-through debugging, use an IDE with Go debugging support (like VS Code with the Go extension) and configure [Delve](https://github.com/go-delve/delve).
*   **Frontend (React):**
    *   Use browser developer tools (Console, Network tabs, React DevTools extension).
    *   Utilize `console.log` statements within components.
    *   Leverage TypeScript's static typing to catch errors during development.

## Core Code Structure

*   `src/backend/`: Contains the Go backend server code.
    *   `cmd/server/main.go`: Main application entry point.
    *   `internal/`: Contains internal packages (config, handler, model, router, service, repository).
        *   `config/`: Configuration loading.
        *   `handler/`: HTTP request handlers.
        *   `model/`: Data structures (API models, DB models, enums).
        *   `router/`: HTTP route definitions.
        *   `service/`: Business logic (e.g., interacting with Gemini API).
        *   `repository/`: Database interaction interfaces.
    *   `go.mod`, `go.sum`: Go module dependency management.
    *   `.env`: (Optional, for local dev) Environment variables like API keys.
*   `src/frontend/`: Contains the React (TypeScript) frontend application code.
    *   `public/`: Static assets.
    *   `src/`: React component source files (components, pages).
    *   `package.json`: Node.js project manifest and dependencies.
    *   `tsconfig.json`: TypeScript configuration.
*   `.gitignore`: Specifies intentionally untracked files that Git should ignore.
*   `README.md`: Project overview and links to other docs.
*   `DEVELOPMENT.md`: This file - detailed setup and development instructions.
*   `GUIDELINES.md`: Solo project development best practices.
*   `PROJECT_DESCRIPTION.md`: Project goals, vision, background.
*   `APPLICATION_DESCRIPTION.md`: Application features, workflow, target users.
*   `Idea.md`: Details on the "Fast Escape Room Shorts" feature.
*   `AI-INSTRUCTIONS.md`: Instructions for the prompt-generating AI.
*   `AI-INSTRUCTIONS-IMAGEGEN.md`: Instructions for the image-generating AI. 