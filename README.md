# File Storage API with Authentication

A simple, secure file storage API built with Go and Gin, allowing users to upload, list, download, and delete files with authentication. Think of it as a mini Dropbox for personal file management!

## Features

- **User Authentication**: Register and login with JWT-based auth.
- **File Upload**: Upload files securely with user-specific storage.
- **File Management**: List, download, and delete files per user.
- **Database Integration**: PostgreSQL for metadata storage.
- **Secure**: Files are tied to authenticated users; no global access.

## Tech Stack

- **Backend**: Go with Gin framework for HTTP routing.
- **Database**: PostgreSQL for storing file metadata.
- **Authentication**: JWT tokens via middleware.
- **File Handling**: Local file system storage with unique IDs.

## Project Structure

```
file-storage-api-with-auth/
├── controllers/          # Auth controllers (register, login)
├── db/                   # Database connection and setup
├── handlers/             # File and CRUD handlers
├── middlewares/          # Auth middleware for JWT
├── models/               # Data models (e.g., File struct)
├── routes/               # Route definitions
├── .env                  # Environment variables (DB creds, upload dir)
├── main.go               # Entry point
└── README.md             # This file
```

## Setup Instructions

### Prerequisites
- Go (1.19+)
- PostgreSQL
- Git

### 1. Clone the Repo
```bash
git clone https://github.com/Fonate-Michael/File-Storage-API-with-Authentication
cd file-storage-api-with-auth
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Set Up Environment Variables
Create a `.env` file in the root with:
```
DB_USER=your_db_user
DB_PASS=your_db_password
DB_NAME=your_db_name
DB_SSL=disable
UPLOADS_DIR=/path/to/your/uploads/directory
```
- Replace with your PostgreSQL credentials.
- Ensure `UPLOADS_DIR` is a writable path (e.g., `./uploads`).

### 4. Set Up Database
Create the tables in PostgreSQL (based on your schema):
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(200) NOT NULL,
    last_name VARCHAR(200) NOT NULL,
    username VARCHAR(200) UNIQUE NOT NULL,
    email VARCHAR(200) UNIQUE NOT NULL,
    password TEXT NOT NULL
);

CREATE TABLE meta_data (
    id UUID PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    filename VARCHAR(300) NOT NULL,
    filepath VARCHAR(300) NOT NULL UNIQUE,
    date_created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 5. Run the Server
```bash
go run main.go
```
- Server starts on `http://localhost:8000`.
- Check logs for DB connection and upload directory creation.

## API Endpoints

All protected routes require a JWT token in the `Authorization` header (e.g., `Bearer <token>`).

### Auth
- **POST /register**: Register a new user.
  - Body: `{"username": "user", "password": "pass"}`
- **POST /login**: Login and get JWT.
  - Body: `{"username": "user", "password": "pass"}`
  - Response: `{"token": "jwt_token"}`

### Files (Protected)
- **POST /upload**: Upload a file (multipart form with "file" key).
- **GET /files**: List user's files.
- **GET /files/:id**: Download a file by ID.
- **DELETE /files/:id**: Delete a file by ID.

## Usage Examples

### Register & Login (via curl)
```bash
curl -X POST http://localhost:8000/register -H "Content-Type: application/json" -d '{"username": "testuser", "password": "testpass"}'

curl -X POST http://localhost:8000/login -H "Content-Type: application/json" -d '{"username": "testuser", "password": "testpass"}'
# Copy token from response
```

### Upload a File
```bash
curl -X POST http://localhost:8000/upload -H "Authorization: Bearer <token>" -F "file=@/path/to/your/file.txt"
```

### List Files
```bash
curl -X GET http://localhost:8000/files -H "Authorization: Bearer <token>"
```

### Download a File
```bash
curl -X GET http://localhost:8000/files/<file-id> -H "Authorization: Bearer <token>" -o downloaded_file.txt
```

### Delete a File
```bash
curl -X DELETE http://localhost:8000/files/<file-id> -H "Authorization: Bearer <token>"
```

## Notes
- Files are stored locally in `UPLOADS_DIR` with unique UUIDs.
- Each file is linked to the authenticated user for security.
- No file size limits enforced—add if needed.
- For production, set `GIN_MODE=release` and secure DB/paths.

## Contributing
Fork, make changes, and submit a PR. Keep it fun!

## License
MIT (or whatever you prefer).

---
Built with ❤️ in Go. Hehehe, mini Dropbox vibes! 🚀
