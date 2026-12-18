# FeatureBoard

Um board de sugestões de features onde os usuários podem enviar ideias e votar nas mais populares.

O frontend é um app **Next.js 16** (App Router) e a API é escrita em **Go**, servida pelo próprio Next.js através do experimento `experimental.goRoutes` (convenção de arquivo `route.go`) — ou seja, `next dev` / `next build` compilam as rotas `.go` e tudo roda em um único processo.

## Funcionalidades

- **Listagem de features** ordenada por número de votos (`votes DESC`), renderizada no servidor sem cache (`force-dynamic` + `cache: "no-store"`).
- **Envio de sugestões** via formulário com validação **Zod** no cliente (React Hook Form + `zodResolver`) e de novo no servidor (Server Action).
  - `title`: obrigatório, 1 a 150 caracteres
  - `description`: obrigatória, 1 a 2000 caracteres
- **Voto (upvote)** em qualquer feature com um clique, com `startTransition` para atualização otimista da UI.
- **Feedback de erros**: mensagens por campo (`role="alert"`), erro raiz para falhas de rede/API e botões desabilitados durante o submit.
- **Server Actions** (`src/app/actions.ts`) como único ponto de contato do cliente com a API — o navegador nunca fala direto com o endpoint Go.

## Stack

| Camada | Tecnologias |
| --- | --- |
| Frontend | Next.js 16.5 (App Router, Server Components, Server Actions), React 19, TypeScript 5 |
| Estilos | Tailwind CSS 4 (via loader `@tailwindcss/turbopack`) |
| Formulários | react-hook-form + @hookform/resolvers + Zod 4 |
| Backend | Go 1.27 com rotas `route.go` (experimento `goRoutes`), `net/http` |
| Banco | PostgreSQL via `jackc/pgx/v5` (pool) e `godotenv` |
| Qualidade | Biome (lint + format), React Compiler (`reactCompiler: true`) |
| Gerenciador | pnpm |

## Estrutura

```
src/
├── app/
│   ├── page.tsx              # Server Component: busca as features e renderiza o board
│   ├── layout.tsx            # Root layout (fontes Geist, metadata)
│   ├── actions.ts            # Server Actions: createFeature, voteFeature
│   └── api/
│       ├── features/route.go # GET / POST / PATCH /api/features (Go)
│       └── hello/route.go    # GET /api/hello (Go, smoke test)
├── components/
│   └── feature-board.tsx     # Componente cliente: formulário + lista com votos
└── lib/
    └── features.ts           # featureSchema (Zod) e tipos Feature / FeatureInput

internal/
└── featureapi/api.go         # Lógica compartilhada da API: List, Create, Vote (pgx)
```

## API

Todas as rotas ficam em `src/app/api/**/route.go` e são compiladas pelo Next (requer `experimental.goRoutes` + Turbopack; webpack não é suportado).

| Método | Rota | Descrição |
| --- | --- | --- |
| `GET` | `/api/features` | Lista as features ordenadas por votos |
| `POST` | `/api/features` | Cria uma feature (`{ title, description }`) |
| `PATCH` | `/api/features` | Registra um voto (`{ id }`), incrementa `votes` |
| `GET` | `/api/hello` | Endpoint de teste: `{ "message": "Hello, from GO boy!" }` |

Detalhes do servidor Go:

- Payloads limitados (`16 KB` para criação, `1 KB` para voto).
- Validação de título/descrição repetida no servidor (não confie só no cliente).
- `503 Database unavailable` quando o pool não conecta; `404` para voto em feature inexistente.
- O pool de conexões é singleton (mutex + cache da instância) compartilhado por processo.

## Requisitos

- Node.js 20+ e [pnpm](https://pnpm.io)
- **Go 1.27+** instalado (as rotas `.go` são compiladas pelo Next)
- PostgreSQL acessível

## Configuração

Crie um arquivo `.env` na raiz com:

```bash
DATABASE_URL=postgres://user:password@localhost:5432/featureboard
API_BASE_URL=http://localhost:3000
```

- `DATABASE_URL` — usada pelo Go para conectar no Postgres (o `godotenv` carrega o `.env` automaticamente).
- `API_BASE_URL` — base usada pelo Server Component/Server Actions para chamarem a própria API.

Crie a tabela usada pela API (o schema não está versionado no repositório):

```sql
CREATE TABLE IF NOT EXISTS features (
  id          SERIAL PRIMARY KEY,
  title       TEXT NOT NULL,
  description TEXT NOT NULL,
  votes       INTEGER NOT NULL DEFAULT 0
);
```

## Rodando

```bash
pnpm install
pnpm dev
```

Abra [http://localhost:3000](http://localhost:3000).

### Scripts

| Comando | O que faz |
| --- | --- |
| `pnpm dev` | Sobe o servidor de desenvolvimento (Turbopack) |
| `pnpm build` | Build de produção (compila as rotas Go em um único binário) |
| `pnpm start` | Sobe o build de produção |
| `pnpm lint` | `biome check` |
| `pnpm format` | `biome format --write` |

## Como funciona o fluxo

1. `page.tsx` (Server Component) busca `GET {API_BASE_URL}/api/features` sem cache.
2. O usuário envia o formulário → `createFeature` valida com Zod e faz `POST /api/features`, depois `revalidatePath("/")`.
3. O usuário vota → `voteFeature` valida o `id` e faz `PATCH /api/features`, depois `revalidatePath("/")`.
4. A rota Go delega para `internal/featureapi`, que executa o SQL no Postgres via pgx e responde em JSON.
