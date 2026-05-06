```markdown
# Go Social Platform 🚀

A clean, modular social media application built with **Go (Golang)**, **HTMX**, and **MySQL**. This project demonstrates a solid "Model-Controller-View" architecture in Go, featuring secure authentication and real-time updates without page refreshes.

## 📂 Project Structure

```text
├── database/           # DB Connection logic
├── scr/
│   ├── Controllers/    # Business logic & Route handlers
│   ├── Models/         # Database queries & Structs
│   └── View/           # HTML Templates (HTMX powered)
├── main.go             # Entry point & Routing
└── go.mod              # Dependencies
```

## ✨ Features

- **HTMX Integration**: Smooth, non-refreshing page updates for posting, commenting, and deleting.
- **Secure Authentication**:
  - Password hashing using **Bcrypt**.
  - Session management via `HttpOnly` cookies.
- **Ownership Security**: Server-side checks ensure users can only delete their own posts.
- **Relational Data**: Full support for Posts and Nested Comments.
- **Modular Design**: Separated concerns for easy maintenance and scaling.

## 🛠️ Installation & Setup

1. **Clone the repository**
   ```bash
   git clone <your-repo-link>
   cd <project-folder>
   ```

2. **Database Setup**
   - Import your SQL schema (ensure tables `users`, `posts`, and `comments` exist).
   - Configure your credentials in `database/database.go`.

3. **Install Dependencies**
   ```bash
   go get golang.org/x/crypto/bcrypt
   ```

4. **Run the Application**
   ```bash
   go run main.go
   ```
   The server will start at `http://localhost:8080`.

## 🚀 Usage

- **Register**: Create a new account at `/register`.
- **Login**: Authenticate at `/login` to access the feed.
- **Feed**: Post updates, view others' posts, and add comments.
- **Manage**: Delete your own posts using the secure delete button.

## 🔧 Technical Notes

- **Redirects**: Uses `HX-Redirect` headers to handle full-page transitions during HTMX requests (like Login/Logout).
- **Templates**: Utilizes Go's `html/template` package with custom `FuncMaps` for dynamic data fetching.
- **Routing**: Explicit route handling to prevent "Redirect Loops" between public and private pages.
```

### Quick Tip:
If you want to add a "License" section (like MIT or Apache) later, just append it at the bottom. This file is ready to be committed to your GitHub or GitLab repo!