## Cтруктура проекта
```
RRC-BOT/
│
├── .vscode/
│
├── app/
│   ├── config.local.yaml
│   └── config.prod.yaml
│
├── cmd/
│   └── rrc-bot/
│       └── main.go
│
├── docs/
│   ├── usecase_tests/
│   │   ├── block.sh
│   │   └── request.http
│   └── gitflow.md
│
├── frontend/
│   ├── .idea/
│   ├── node_modules/
│   ├── public/
│   │   └── page_logo1.png
│   ├── src/
│   │   ├── components/
│   │   │   ├── forms/
│   │   │   │   ├── BlockForm.tsx
│   │   │   │   └── LoginForm.tsx
│   │   │   ├── Layout.tsx
│   │   │   ├── Modal.tsx
│   │   │   ├── Nav.tsx
│   │   │   ├── Protected.tsx
│   │   │   └── Table.tsx
│   │   ├── lib/
│   │   │   ├── api.ts
│   │   │   ├── auth.ts
│   │   │   └── storage.ts
│   │   ├── pages/
│   │   │   ├── BlocksPage.tsx
│   │   │   ├── Dashboard.tsx
│   │   │   ├── LoginPage.tsx
│   │   │   ├── MenuBlocksPage.module.css
│   │   │   ├── MenuBlocksPage.tsx
│   │   │   ├── SearchStatsPage.tsx
│   │   │   └── UsersPage.tsx
│   │   ├── services/
│   │   │   ├── auth.service.ts
│   │   │   ├── blocks.service.ts
│   │   │   ├── stats.service.ts
│   │   │   └── users.service.ts
│   │   ├── types/
│   │   │   ├── auth.ts
│   │   │   ├── blocks.ts
│   │   │   └── stats.ts
│   │   ├── App.tsx
│   │   ├── global.d.ts
│   │   ├── index.css
│   │   └── main.tsx
│   ├── .env
│   ├── .gitignore
│   ├── dev
│   ├── index.html
│   ├── LoginPage.tsx
│   ├── package-lock.json
│   ├── package.json
│   ├── postcss.config.js
│   ├── README.md
│   ├── run
│   ├── tailwind.config.js
│   ├── tsconfig.json
│   └── vite.config.ts
│
├── internal/
│   ├── adapter/
│   │   └── mapper/
│   │       └── mapper.go
│   │
│   ├── audit/
│   │   ├── domain/
│   │   │   ├── interfaces.go
│   │   │   └── model.go
│   │   ├── repository/
│   │   │   ├── interface.go
│   │   │   ├── postgres.go
│   │   │   └── search.go
│   │   └── usecase/
│   │       ├── logger.go
│   │       └── search_usecase.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── delivery/
│   │   └── http/
│   │       ├── auth_handler.go
│   │       ├── block_handler.go
│   │       ├── handler.go
│   │       ├── middleware.go
│   │       ├── router_test.go
│   │       ├── router.go
│   │       └── search_handler.go
│   │
│   ├── domain/
│   │   ├── interfaces.go
│   │   └── model.go
│   │
│   ├── feedback/
│   │   ├── handler/
│   │   │   └── handler.go
│   │   ├── models/
│   │   │   └── model.go
│   │   └── repository/
│   │       ├── feedback_test.go
│   │       └── feedback.go
│   │
│   ├── logger/
│   │   ├── logger_test.go
│   │   └── logger.go
│   │
│   ├── menu/
│   │   ├── domain/
│   │   │   ├── interfaces.go
│   │   │   └── model.go
│   │   ├── models/
│   │   │   ├── buttons.go
│   │   │   ├── keyboard.go
│   │   │   └── model.go
│   │   ├── repository/
│   │   │   ├── menu.go
│   │   │   ├── postgres.go
│   │   │   └── update_with_tx_test.go
│   │   └── usecase/
│   │       └── menu_block.go
│   │
│   ├── repository/
│   │   ├── interface.go
│   │   ├── postgres.go
│   │   └── search.go
│   │
│   ├── scheduler/
│   │   ├── cron.go
│   │   └── notify_admin.go
│   │
│   ├── security/
│   │
│   ├── telegram/
│   │   ├── bot.go
│   │   ├── callback.go
│   │   ├── handler.go
│   │   ├── menu.go
│   │   ├── registration.go
│   │   ├── search.go
│   │   ├── start.go
│   │   └── state.go
│   │
│   ├── usecase/
│   │   ├── repository/
│   │   │   ├── auth.go
│   │   │   └── repository.go
│   │   ├── auth_test.go
│   │   ├── auth.go
│   │   ├── service.go
│   │   └── model.go
│   │
│   └── user/
│       ├── domain/
│       ├── repository/
│       └── usecase/
│
├── migrations/
│   ├── 20250616114805_menu_blocks.sql
│   ├── 20250622124510_user_auth.sql
│   ├── 20250623080114_user_registration.sql
│   ├── 20250708095824_create_feedback_table.sql
│   ├── 20250708095825_create_audit_table.sql
│   └── 20250904211010_create_feedback_status.sql
│
├── pkg/
│   ├── db/
│   │   └── postgres.go
│   └── prometheus/
│       └── prometheus.yml
│
├── .gitignore
├── .golangci.yaml
├── compose.yaml
├── Dockerfile
├── go.mod
├── go.sum
├── makefile
└── README.md
```