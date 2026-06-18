# Todo App

App de tarefas com API Go, SQLite e interface Next.js com Tailwind/shadcn-style components. Release standalone roda API e UI no mesmo binario Go.

## Desenvolvimento

```sh
go mod tidy
cd ui && npm install
```

Em terminais separados:

```sh
make dev-api
make dev-ui
```

API: `http://localhost:8080/api`  
UI: `http://localhost:3000`

## Build standalone

```sh
make build-standalone
./dist/todo-app
```

Abra `http://localhost:8080`. SQLite fica em `data/todos.db` por padrao.

## Build Windows

No Linux/macOS, gere o pacote Windows com:

```sh
make package-windows
```

Saidas:

- `dist/todo-app-windows-amd64.exe`
- `dist/todo-app-windows-amd64.zip`
- `dist/todo-app-windows-amd64/start.bat`

No Windows, extraia o zip, execute `start.bat` e abra `http://localhost:8080`.
Nao cole o conteudo do `.bat` no terminal Linux/zsh; ele e comando de Windows.

## Config

- `TODO_ADDR`: endereco HTTP, default `:8080`
- `TODO_DB_PATH`: caminho SQLite, default `data/todos.db`
- `TODO_ENABLE_CORS=1`: habilita CORS para dev separado
- `TODO_CORS_ORIGIN`: origem permitida, default `http://localhost:3000`

## API

- `GET /api/health`
- `GET /api/todos`
- `POST /api/todos` com `{ "title": "Comprar cafe" }`
- `PATCH /api/todos/{id}` com `{ "title": "Novo titulo", "completed": true }`
- `DELETE /api/todos/{id}`