# Go Resume with Supabase

This is a Single Page Application (SPA) resume built with Go (Gin framework) and Vue.js. It uses Supabase for Authentication (Email/Password) and Database (PostgreSQL) for storing resume content.

## Prerequisites

1.  **Go**: Ensure you have Go installed.
2.  **Supabase Project**:
    *   Create a project at [https://supabase.com/](https://supabase.com/).
    *   Get your **Project URL** and **Anon Key** from Project Settings > API.
    *   Get your **JWT Secret** from Project Settings > API.
    *   **Authentication**: Enable Email/Password provider.
    *   **Database**: Run the SQL script in `schema.sql` to create the `resumes` table and policies.

## Setup

1.  **Install Dependencies**:
    ```bash
    go mod tidy
    ```

2.  **Configure Environment**:
    *   Copy `.env.example` to `.env` (or create `.env` manually).
    *   Fill in your Supabase credentials:
        ```env
        SUPABASE_URL=your_project_url
        SUPABASE_KEY=your_anon_key
        JWT_SECRET=your_jwt_secret
        ```

3.  **Create Admin User**:
    *   Go to Supabase Dashboard > Authentication > Users.
    *   Add a user with your email and password.
    *   This user will be able to log in to the Admin Dashboard.

4.  **Run the Application**:
    ```bash
    go run main.go
    ```

5.  **Access the App**:
    *   **Resume (Public)**: [http://localhost:8080](http://localhost:8080)
    *   **Admin Dashboard**: [http://localhost:8080/admin/](http://localhost:8080/admin/) (Login with the user you created).

## Features

*   **Public Resume**: Displays your resume sections (Home, About, Journey, Projects, Contact).
*   **Admin Dashboard**: Secure login via Supabase Auth to edit all resume content.
*   **Dynamic Content**: Resume data is stored in Supabase PostgreSQL (as JSONB) and can be updated instantly.
*   **Images**: Use URLs for images.

## Project Structure

*   `main.go`: Entry point.
*   `handlers/`: API request handlers (Auth, Resume).
*   `models/`: Data structures.
*   `routes/`: URL routing.
*   `middleware/`: Authentication middleware (Supabase JWT verification).
*   `config/`: Supabase configuration.
*   `public/`: Static files (HTML, Vue.js).
*   `schema.sql`: Database schema migration script.
