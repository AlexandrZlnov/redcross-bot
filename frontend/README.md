# Telegram Admin Panel

## 1) RUN

Запуск в режиме разработки: `npm run dev` 
Панель запустится по адресу: `http://localhost:5173`  
Откройте этот адрес в браузере.  


## 2) REQUIREMENTS

**Требования к API бэкенда**  
Go-бэкенд должен поддерживать следующие маршруты:  
- POST /auth — возвращает { access_token, refresh_token }
- POST /auth/refresh
- POST /auth/logout
- GET /admin/blocks
- POST /admin/blocks
- PATCH /admin/blocks
- PATCH /admin/blocks/search-visibility
- GET /admin/search-stats/top
- GET /admin/search-stats/worst
- GET /admin/employees

------------------------------------------------------------------------------------------------
------------------------------------------------------------------------------------------------

React Admin Panel for Go Telegram Bot — Full Package
Below is a ready-to-run React + Vite + TypeScript admin panel that works against your Go backend routes. It includes:
•	Auth (login, refresh, logout) using JWT stored in memory with refresh-token fallback
•	Menu Blocks CRUD UI (Create/Update, toggle search visibility)
•	Search stats (Top / Worst queries)
•	Users list page (wired to /admin/employees — you can adjust to your actual endpoint)
•	Route guarding, API client with interceptors, minimal UI with Tailwind + shadcn/ui
Copy the files into a new repo, run npm i and npm run dev. Adjust VITE_API_BASE_URL in .env.
 
Project Structure
./frontend/
├─ .env.example
├─ index.html
├─ package.json
├─ tsconfig.json
├─ vite.config.ts
├─ postcss.config.js
├─ tailwind.config.js
└─ src/
   ├─ main.tsx
   ├─ App.tsx
   ├─ lib/
   │  ├─ api.ts
   │  ├─ auth.ts
   │  └─ storage.ts
   ├─ components/
   │  ├─ Layout.tsx
   │  ├─ Nav.tsx
   │  ├─ Protected.tsx
   │  ├─ Table.tsx
   │  ├─ Modal.tsx
   │  └─ forms/
   │     ├─ BlockForm.tsx
   │     └─ LoginForm.tsx
   ├─ pages/
   │  ├─ LoginPage.tsx
   │  ├─ Dashboard.tsx
   │  ├─ BlocksPage.tsx
   │  ├─ UsersPage.tsx
   │  └─ SearchStatsPage.tsx
   ├─ services/
   │  ├─ auth.service.ts
   │  ├─ blocks.service.ts
   │  ├─ stats.service.ts
   │  └─ users.service.ts
   └─ types/
      ├─ auth.ts
      ├─ blocks.ts
      └─ stats.ts
 
------------------------------------------------------------------------------------------------
------------------------------------------------------------------------------------------------
