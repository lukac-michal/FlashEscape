# Solo Project Development Guidelines

Working on a solo project offers flexibility, but structure and best practices enhance productivity and code quality. Here are some guidelines:

## 1. Break It Down (Task Management)

*   **Decomposition:** Divide large features (e.g., Scheduling, Idea Generation) into smaller, manageable tasks.
*   **Tracking:** Use a simple method like a `TODO.md` file, a physical list, or a digital tool (Trello, GitHub Projects) to track task progress.
*   **Granularity:** Aim for tasks that can ideally be completed within a single coding session or lead to a single Git commit.
    *   *Example:* "Implement Scheduling" -> "Design Scheduling API endpoint," "Create DB schema for scheduled posts," "Build React component for scheduling form," etc.

## 2. Prioritize Ruthlessly (MVP Mindset)

*   **Minimum Viable Product (MVP):** Identify the absolute essential features needed for the app's core purpose.
*   **Focus:** Build the MVP first. For this app, maybe start with scheduling to just *one* platform (e.g., YouTube Shorts) without advanced AI features.
*   **Build Incrementally:** Get the core MVP working end-to-end before adding complexity or secondary features.

## 3. Version Control Discipline (Git)

*   **Commit Often:** Make small, frequent commits with logical changes.
*   **Meaningful Messages:** Write clear commit messages explaining the *why* behind the change (e.g., "feat: Add basic scheduling API endpoint" or "fix: Correct API response parsing"). Follow conventional commit message formats if possible.
*   **Use Branches:** Even when solo, use feature branches (`git checkout -b feature/youtube-scheduling`). This keeps `main` stable and organized. Merge completed features back into `main`.

## 4. Documentation is Your Friend

*   **Project Docs:** Keep `README.md`, `DEVELOPMENT.md`, `PROJECT_DESCRIPTION.md`, and `APPLICATION_DESCRIPTION.md` up-to-date.
*   **Code Docs:** Add comments to explain complex logic, API interactions, or non-obvious decisions. Consider using GoDoc for Go and TSDoc/JSDoc for TypeScript/JavaScript.

## 5. Consistent Code Style

*   **Automation:** Use formatters like `gofmt` for Go and Prettier for React/TypeScript.
*   **Linting:** Use linters like ESLint for React/TypeScript to catch potential errors and enforce style.
*   **Consistency:** Adhere to established conventions for each language. This improves readability significantly.

## 6. Automated Testing

*   **Value:** Tests verify functionality and prevent regressions, saving time in the long run.
*   **Backend (Go):** Use the built-in `testing` package for unit tests (handlers, logic, utilities). Consider integration tests later.
*   **Frontend (React):** Use Jest and React Testing Library for component unit tests. Consider end-to-end tests (Cypress, Playwright) for complex user flows later.

## 7. Configuration Management

*   **No Hardcoding:** Avoid embedding API keys, secrets, or environment-specific values directly in the code.
*   **Environment Variables:** Use `.env` files (added to `.gitignore`) and libraries (`godotenv` for Go, built-in support in React) to manage configuration.

## 8. Keep It Simple (KISS) & Refactor

*   **Simplicity:** Avoid unnecessary complexity or premature optimization. Solve the immediate problem clearly.
*   **Refactoring:** Periodically review and refactor code to improve clarity, reduce duplication, and enhance design as your understanding evolves.

## 9. Regularly Run/Test the Whole App

*   **Integration:** Don't develop backend and frontend in isolation for too long. Regularly run both together and test the full user workflows.

## 10. Stay Motivated

*   **Self-Discipline:** Solo projects require consistent effort.
*   **Small Wins:** Acknowledge and celebrate completing tasks or features.
*   **Breaks:** If stuck, step away or switch to a different small task. Revisit the project vision if needed. 