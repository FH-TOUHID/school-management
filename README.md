# SMS — School Management System

A full-stack, role-based school management system developed as a university project for a single school in Bangladesh. SMS connects academic administration, student and teacher records, attendance, class routines, examinations, results and school notices in one responsive web application.

**Frontend:** React · Vite · Tailwind CSS  
**Backend:** Go (Golang) · REST API · Standard library  
**Storage:** Local JSON files · No external database required

## Features

- **Authentication:** School-issued login IDs, password changes, session-based authentication and role-based access control.
- **Academic management:** Academic sessions, classes, sections, subjects and class-subject mappings.
- **Student management:** Student profiles, enrolment details, roll numbers, search and filters.
- **Teacher management:** Teacher profiles and teaching assignments by class, section and subject.
- **Attendance:** Daily attendance marking and historical records.
- **Class routine:** Weekly timetable with teacher and class-slot conflict validation.
- **Examinations and results:** Exam creation, subject-wise marks, server-calculated grades and result publication.
- **Notices:** Draft, publish and pin announcements for selected audiences.
- **Data protection:** Local JSON persistence, atomic file updates and an offline backup, verification and restore utility.
- **Responsive interface:** Separate workspaces for administrators, teachers and students.

## User roles

| Feature | Admin | Teacher | Student |
| --- | --- | --- | --- |
| Manage academic structure | Yes | View relevant information | View relevant information |
| Manage student and teacher profiles | Yes | Assigned students only (view) | Own profile (view) |
| Create login accounts and link profiles | Yes | No | No |
| Record attendance | Yes | Assigned classes | Own attendance (view) |
| Manage class routine | Yes | Own routine (view) | Class routine (view) |
| Enter exam marks | Yes | Assigned subjects | No |
| Publish examination results | Yes | No | Published own results (view) |
| Manage notices | Yes | Allowed notices (view) | Allowed notices (view) |

New teacher and student accounts must change their temporary passwords. An administrator must link each school account to the appropriate teacher or student profile before the account can access its academic records.

## Technology stack

| Layer | Technology |
| --- | --- |
| UI | React 19, Tailwind CSS 4, Lucide React |
| Routing | React Router |
| Development and build | Vite 8 |
| Backend | Go 1.22+ (`net/http` and standard library) |
| Communication | HTTP JSON API with session cookies |
| Persistence | Local JSON files |
| Code quality | ESLint, Go tests, `go vet` |
| Version control | Git and GitHub |

## System architecture

```mermaid
flowchart TD
    A[Administrator] --> UI[React frontend]
    T[Teacher] --> UI
    S[Student] --> UI
    UI <-->|HTTP / JSON + session cookie| API[Go HTTP API]
    API --> AUTH[Authentication and authorization]
    AUTH --> SCHOOL[Academic and school services]
    AUTH --> OPS[Attendance and routine services]
    AUTH --> EXAM[Exams, results and notices]
    AUTH --> STORE[JSON file store]
    SCHOOL --> STORE
    OPS --> STORE
    EXAM --> STORE
    STORE --> DATA[(Local JSON files)]
```

The frontend sends requests to the Go backend. The backend authenticates users, validates permissions and data, and reads or updates JSON files. The browser does not write directly to storage.

## Project structure

Selected directories and entry points:

```text
school-management/
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── auth/
│   │   ├── components/
│   │   ├── context/
│   │   ├── hooks/
│   │   ├── layouts/
│   │   ├── pages/
│   │   ├── services/
│   │   ├── utils/
│   │   └── App.jsx
│   ├── package.json
│   └── vite.config.js
├── backend/
│   ├── cmd/
│   │   ├── server/
│   │   ├── create-admin/
│   │   └── data-backup/
│   ├── internal/
│   │   ├── auth/
│   │   ├── school/
│   │   └── storage/
│   ├── data/                 # Local runtime data; not shared on GitHub
│   └── go.mod
├── .gitignore
└── README.md
```

## Getting started

### Prerequisites

- Git
- Go 1.22 or newer
- Node.js 24 LTS recommended for the current frontend toolchain, with npm
- A modern web browser

The following commands use Bash (Linux/macOS or a compatible shell).

### 1. Clone the repository

```bash
git clone https://github.com/FH-TOUHID/school-management.git
cd school-management
```

### 2. Install frontend dependencies

```bash
cd frontend
npm ci
cd ..
```

The backend uses Go's standard library; no separate database installation is required.

### 3. Create the first administrator (fresh installation only)

From the repository root:

```bash
cd backend
read -rsp 'Choose an admin password (12–128 characters): ' ADMIN_INITIAL_PASSWORD
printf '\n'
ADMIN_INITIAL_PASSWORD="$ADMIN_INITIAL_PASSWORD" go run ./cmd/create-admin
unset ADMIN_INITIAL_PASSWORD
```

Enter the administrator's name and chosen school login ID when prompted. Use a strong, unique password; do not publish it. The command refuses to create another administrator if one already exists. **Skip this step if your existing administrator account is already configured.**

### 4. Start the backend (Terminal 1)

From the repository root:

```bash
cd backend
go run ./cmd/server
```

If you are already in the `backend` directory, run only `go run ./cmd/server`.

Backend: `http://localhost:8080`  
Health check: `http://localhost:8080/api/health`

### 5. Start the frontend (Terminal 2)

Open a second terminal in the repository root:

```bash
cd frontend
npm run dev
```

Open **[http://localhost:5173](http://localhost:5173)** and sign in using the administrator credentials created earlier. Keep both terminals running. Press `Ctrl+C` in each terminal to stop its server.

If Vite chooses another port because 5173 is busy, stop the conflicting process or use `npm run dev -- --port 5173 --strictPort`. The default backend CORS configuration expects exactly `http://localhost:5173`, not `http://127.0.0.1:5173`.

## First-time school setup

1. Sign in as administrator and open **Academics**. Configure classes, sections, subjects and subject mappings.
2. Add student and teacher profiles, including teaching assignments.
3. Open **Accounts**, create teacher and student logins and link them to their profiles.
4. Share temporary passwords privately. Users change their passwords at first login.
5. Configure class routines, record attendance, create exams, enter marks and publish results or notices as needed.

A fresh installation starts with empty school records; existing local data is not included in the repository.

## API overview

| Method | Endpoint | Access / purpose |
| --- | --- | --- |
| GET | `/api/health` | Public health check |
| POST | `/api/auth/login` | Authenticate |
| GET | `/api/auth/me` | Current session |
| POST | `/api/auth/logout` | End session |
| POST | `/api/auth/change-password` | Change own password |
| GET, POST | `/api/admin/users` | Admin account management |
| GET | `/api/school` | Role-scoped school records |
| PUT | `/api/school` | Admin school record updates |
| GET | `/api/operations` | Role-scoped attendance and routine |
| PUT | `/api/operations/attendance` | Admin or authorized teacher |
| PUT, DELETE | `/api/operations/routine` | Admin routine management |
| GET | `/api/assessments` | Role-scoped exams, results and notices |
| POST | `/api/assessments` | Admin or authorized teacher actions |

Protected endpoints enforce session and role checks. Write requests use the `X-Requested-With: XMLHttpRequest` header, and JSON bodies use `Content-Type: application/json`. The frontend includes session cookies automatically. The server further validates action-level permissions for teaching assignments and publication.

## Data storage

The Go server initializes missing collections under `backend/data/` by default. The principal runtime files are:

| File | Contents |
| --- | --- |
| `users.json` | User accounts, roles and password hashes |
| `sessions.json` | Hashed session tokens, expiry and account references |
| `school_records.json` | Academic structure, students, teachers and account-profile links |
| `attendance_routine.json` | Attendance records and timetable entries |
| `exams_results_notices.json` | Exam definitions, marks and notices used to calculate and publish results |

Other collection files may exist from earlier development stages. The principal files above represent the current storage model, not a relational database schema.

File writes use temporary files and atomic replacement. In-process locking and revision checks help prevent lost updates. The storage is intended for **one running Go server process per data directory**. Never commit school records, session files, password hashes or backups to GitHub.

## Backup and restore

Stop the backend and all other processes writing to its data directory before making a snapshot. From `backend/`:

```bash
mkdir -p "$HOME/sms-backups"
chmod 700 "$HOME/sms-backups"
SNAP="$HOME/sms-backups/snapshot-$(date +%Y%m%d-%H%M%S)"
go run ./cmd/data-backup backup -source data -dest "$SNAP"
go run ./cmd/data-backup verify -source "$SNAP"
```

Restore into a **new** directory (the destination must not exist):

```bash
RESTORE="$HOME/sms-backups/restored-$(date +%Y%m%d-%H%M%S)"
go run ./cmd/data-backup restore -source "$SNAP" -dest "$RESTORE"
```

To test the restored data separately, run:

```bash
DATA_DIR="$RESTORE" ADDR=localhost:8081 go run ./cmd/server
```

Check `http://localhost:8081/api/health`. Stop the rehearsal server after testing. The original data directory is untouched. The utility uses a checksum manifest, and backup/restore resets saved sessions in the destination so users need to sign in again. Backups are private but not encrypted by the utility; protect them accordingly. A checksum detects file changes but does not authenticate a backup against malicious replacement.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `ADDR` | `localhost:8080` | Go server listen address |
| `DATA_DIR` | `data` | Storage directory, relative to backend working directory |
| `CORS_ORIGIN` | `http://localhost:5173` | Allowed frontend origin |
| `COOKIE_SECURE` | `false` | Enable secure cookies for HTTPS deployment |
| `VITE_API_BASE_URL` | `http://localhost:8080` | Frontend API base URL |
| `ADMIN_INITIAL_PASSWORD` | Not set | First administrator password, used only by the creation command |

Do not put secrets in committed environment files. Restart the relevant development server after changing its configuration.

## Testing and build

Backend (from `backend/`):

```bash
go test -count=1 -v ./...
go vet ./...
go build ./...
go test -race ./...
```

The race detector may require a supported C compiler and CGO. Tests cover authentication, storage, school workflows, security middleware and backup/restore.

Frontend (from `frontend/`):

```bash
npm run lint
npm run build
```

The production frontend bundle is generated in `frontend/dist/`. For manual regression testing, sign in with each role, verify allowed and denied actions, check academic workflows, and confirm that saved records survive a backend restart. Test backup/restore using a separate destination before relying on it.

## Security and project scope

- Salted PBKDF2-HMAC-SHA256 password hashing; random session tokens stored as hashes.
- HttpOnly, SameSite session cookies, with Secure enabled through configuration for HTTPS.
- Login attempt limiting, server-side role checks, request validation and CORS/write-request protections.
- Security headers and non-cacheable API responses.
- No external database, no parent portal, no fee or accounting module, and no multi-school tenancy.
- Academic year promotion and complete historical student migration are not implemented; changing the active year is restricted when student records already exist.
- Intended for local academic demonstration and single-process use. Public production deployment requires HTTPS, appropriate hosting configuration, operational safeguards and further security review.

## Author

Developed as a university software project by [FH-TOUHID](https://github.com/FH-TOUHID).
