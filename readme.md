# 🚀 Go API - Sistema de Posts e Usuários

Uma API feita em Golang com o padrão REST e GraphQL, seguindo os princípios da Clean Architecture, com operações CRUD para usuários e posts.

## 📋 Índice

- [Tecnologias](#-tecnologias)
- [Arquitetura](#-arquitetura)
- [Estrutura do Projeto](#-estrutura-do-projeto)
- [Banco de Dados](#-banco-de-dados)
- [Instalação](#-instalação)
- [Cache Redis](#-cache-redis)
- [API GraphQL](#-api-graphql)
- [Endpoints](#-endpoints)
- [Exemplos de Uso](#-exemplos-de-uso)
- [Exemplos GraphQL](#-exemplos-graphql)
- [Segurança](#-segurança)

## 🛠 Tecnologias

- **Go 1.25.1** - Linguagem de programação
- **Gin** - Framework web HTTP
- **GORM** - ORM para Go
- **MySQL** - Banco de dados relacional
- **Redis** - Cache em memória
- **bcrypt** - Hash de senhas
- **GraphQL (gqlgen)** - API GraphQL para queries flexíveis

## 🏗 Arquitetura

O projeto segue os princípios da **Clean Architecture** com as seguintes camadas:

```
┌─────────────────┐
│   Controllers   │  ← HTTP Handlers
├─────────────────┤
│    Use Cases    │  ← Regras de Negócio
├─────────────────┤
│  Repositories   │  ← Acesso aos Dados
├─────────────────┤
│     Models      │  ← Entidades
├─────────────────┤
│    Database     │  ← Infraestrutura
└─────────────────┘
```

### Benefícios da Arquitetura:
- ✅ **Separação de responsabilidades**
- ✅ **Testabilidade**
- ✅ **Manutenibilidade**
- ✅ **Flexibilidade**
- ✅ **Injeção de dependência**

## 📁 Estrutura do Projeto

```
api-go/
├── cache/
│   └── cache.go             # Serviço de cache Redis
├── cmd/
│   └── main.go              # Ponto de entrada da aplicação
├── controller/
│   ├── user_controller.go   # Handlers HTTP para usuários
│   └── post_controller.go   # Handlers HTTP para posts
├── usecase/
│   ├── user_usecase.go      # Regras de negócio para usuários
│   └── post_usecase.go      # Regras de negócio para posts
├── repository/
│   ├── user_repository.go   # Acesso aos dados de usuários
│   └── post_repository.go   # Acesso aos dados de posts
├── model/
│   ├── user.go              # Modelo de dados do usuário
│   └── post.go              # Modelo de dados do post
├── db/
│   └── database.go          # Configuração do banco de dados
├── graph/                   # 🆕 GraphQL Implementation
│   ├── schema.graphqls      # Schema GraphQL
│   ├── schema.resolvers.go  # Resolvers customizados
│   ├── generated.go         # Código gerado pelo gqlgen
│   ├── resolver.go          # Resolver principal
│   ├── converters.go        # Funções auxiliares
│   └── model/               # Modelos GraphQL gerados
├── gqlgen.yml              # Configuração do gqlgen
├── go.mod                   # Dependências do Go
├── go.sum                   # Checksums das dependências
└── readme.md               # Documentação
```

## 🗄 Banco de Dados

### Estrutura SQL:
```sql
CREATE TABLE users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME NULL
);

CREATE TABLE posts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    author_id BIGINT UNSIGNED NOT NULL,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME NULL,
    FOREIGN KEY (author_id) REFERENCES users(id)
);
```

### Relacionamentos:
- **User** → **Posts** (1:N) - Um usuário pode ter muitos posts
- **Post** → **User** (N:1) - Um post pertence a um usuário

### Configuração da Conexão:
```go
// DSN (Data Source Name) com parâmetros essenciais
dsn := "root:password@tcp(127.0.0.1:3306)/database?charset=utf8mb4&parseTime=True&loc=Local"
```

**Parâmetros obrigatórios:**
- `parseTime=True` - Corrige erro de scan em campos DateTime
- `charset=utf8mb4` - Suporte completo a UTF-8 (emojis, caracteres especiais)
- `loc=Local` - Timezone local do sistema

## 🚀 Instalação

### Pré-requisitos:
- Go 1.25.1 ou superior
- MySQL 8.0 ou superior
- Redis 6.0 ou superior (opcional)
- Make (opcional, mas recomendado)

### 🛠️ Setup Rápido com Makefile

```bash
# 1. Clone o repositório
git clone <url-do-repositorio>
cd api-go

# 2. Setup completo do projeto
make setup

# 3. Execute a aplicação
make run
```

### 📋 Comandos do Makefile

```bash
make run         # Executa a aplicação
make build       # Compila a aplicação
make deps        # Instala dependências
make graphql-gen # Regenera código GraphQL
make setup       # Setup completo do projeto
make clean       # Limpa arquivos gerados
make help        # Mostra ajuda
```

###  Setup Manual (sem Makefile)

1. **Clone o repositório:**
```bash
git clone <url-do-repositorio>
cd api-go
```

2. **Instale as dependências:**
```bash
go mod download
```

3. **Configure o banco de dados:**
```bash
# Crie o banco de dados
mysql -u root -p
CREATE DATABASE api_go;
```

4. **Regenere o GraphQL (se necessário):**
```bash
go install github.com/99designs/gqlgen@latest
gqlgen generate
```

5. **Configure as variáveis de ambiente (opcional):**
```bash
# Linux/Mac
export DATABASE_URL="root:senha@tcp(127.0.0.1:3306)/api_go?charset=utf8mb4&parseTime=True&loc=Local"
export REDIS_URL="localhost:6379"
export REDIS_PASSWORD=""

# Windows PowerShell
$env:DATABASE_URL="root:senha@tcp(127.0.0.1:3306)/api_go?charset=utf8mb4&parseTime=True&loc=Local"
$env:REDIS_URL="localhost:6379"
$env:REDIS_PASSWORD=""
```

**Parâmetros importantes na DSN:**
- `charset=utf8mb4` - Suporte completo a UTF-8
- `parseTime=True` - Parse automático de campos time.Time
- `loc=Local` - Usa timezone local

6. **Execute a aplicação:**
```bash
# Com Makefile (recomendado)
make run

# Sem Makefile
go run cmd/main.go
```

A API estará disponível em: `http://localhost:8000`

2. **Instale as dependências:**
```bash
go mod download
```

3. **Configure o banco de dados:**
```bash
# Crie o banco de dados
mysql -u root -p
CREATE DATABASE api_go;
```

4. **Regenere o GraphQL (se necessário):**
```bash
go install github.com/99designs/gqlgen@latest
gqlgen generate
```

5. **Configure as variáveis de ambiente (opcional):**
```bash
# Linux/Mac
export DATABASE_URL="root:senha@tcp(127.0.0.1:3306)/api_go?charset=utf8mb4&parseTime=True&loc=Local"
export REDIS_URL="localhost:6379"
export REDIS_PASSWORD=""

# Windows PowerShell
$env:DATABASE_URL="root:senha@tcp(127.0.0.1:3306)/api_go?charset=utf8mb4&parseTime=True&loc=Local"
$env:REDIS_URL="localhost:6379"
$env:REDIS_PASSWORD=""
```

**Parâmetros importantes na DSN:**
- `charset=utf8mb4` - Suporte completo a UTF-8
- `parseTime=True` - Parse automático de campos time.Time
- `loc=Local` - Usa timezone local

**Configuração do Redis:**
- Se Redis não estiver disponível, a API continua funcionando sem cache
- Cache melhora significativamente a performance das consultas

5. **Execute a aplicação:**
```bash
go run cmd/main.go
```

A API estará disponível em: `http://localhost:8000`

## ⚡ Cache Redis

### Funcionalidades do Cache
- ✅ **Cache automático** para operações de leitura (GET)
- ✅ **Invalidação inteligente** nas operações de escrita
- ✅ **Fallback graceful** - funciona sem Redis
- ✅ **TTL configurável** por tipo de operação

### Estratégias de Cache

#### **Operações de Leitura (com cache)**
| Endpoint | TTL | Chave do Cache |
|----------|-----|----------------|
| `GET /users` | 5 min | `users:all` |
| `GET /users/:id` | 10 min | `user:{id}` |
| `GET /posts` | 5 min | `posts:all` |
| `GET /posts/:id` | 10 min | `post:{id}` |
| `GET /posts/author/:id` | 7 min | `posts:author:{id}` |

#### **Invalidação de Cache**
- **Criar usuário**: Invalida `users:all`
- **Criar post**: Invalida `posts:all` e `posts:author:{author_id}`
- **Atualizar post**: Invalida caches específicos do post e listas
- **Deletar post**: Remove todos os caches relacionados

## 🎯 API GraphQL

### Funcionalidades GraphQL
- ✅ **Schema flexível** com tipos User e Post
- ✅ **Field Resolvers** para relacionamentos automáticos
- ✅ **Queries combinadas** - buscar user + posts em uma requisição
- ✅ **Mutations** para criação de dados
- ✅ **GraphQL Playground** integrado para testes
- ✅ **Integração com cache Redis** para performance

### Schema GraphQL

```graphql
type User {
  id: ID!
  name: String!
  email: String!
  posts: [Post!]!          # 🔗 Resolvido automaticamente
  createdAt: String!
  updatedAt: String!
}

type Post {
  id: ID!
  title: String!
  content: String!
  authorID: ID!
  author: User!            # 🔗 Resolvido automaticamente
  createdAt: String!
  updatedAt: String!
}

type Query {
  # Queries simples
  users: [User!]!
  user(id: ID!): User
  posts: [Post!]!
  post(id: ID!): Post
  postsByAuthor(authorID: ID!): [Post!]!
  
  # Query combinada
  userWithPosts(id: ID!): User
}

type Mutation {
  createUser(input: CreateUserInput!): User!
  createPost(input: CreatePostInput!): Post!
}
```

### Field Resolvers Automáticos

O GraphQL implementa **field resolvers** que resolvem relacionamentos automaticamente:

- **`User.posts`**: Quando você busca um usuário e inclui o campo `posts`, o resolver automaticamente busca todos os posts desse usuário
- **`Post.author`**: Quando você busca um post e inclui o campo `author`, o resolver automaticamente busca os dados do autor

Isso significa que você pode fazer queries complexas como:

```graphql
query GetUserWithPosts {
  user(id: "1") {
    id
    name
    email
    posts {
      id
      title
      content
      createdAt
    }
  }
}
```

**O GraphQL vai executar:**
1. Buscar o usuário pelo ID
2. Automaticamente buscar todos os posts desse usuário
3. Retornar tudo em uma única response

### Exemplos de Queries GraphQL

#### 1. Buscar usuário simples
```graphql
query GetUser {
  user(id: "1") {
    id
    name
    email
  }
}
```

#### 2. Buscar usuário com seus posts
```graphql
query GetUserWithPosts {
  userWithPosts(id: "1") {
    id
    name
    email
    posts {
      id
      title
      content
      createdAt
    }
  }
}
```

#### 3. Buscar post com autor
```graphql
query GetPostWithAuthor {
  post(id: "1") {
    id
    title
    content
    author {
      id
      name
      email
    }
  }
}
```

#### 4. Listar todos os posts com autores
```graphql
query GetAllPostsWithAuthors {
  posts {
    id
    title
    content
    author {
      id
      name
      email
    }
  }
}
```

#### 5. Buscar posts de um autor específico
```graphql
query GetPostsByAuthor {
  postsByAuthor(authorID: "1") {
    id
    title
    content
    createdAt
  }
}
```

### Mutations GraphQL

#### Criar usuário
```graphql
mutation CreateUser {
  createUser(input: {
    name: "João Silva"
    email: "joao@email.com"
    password: "123456"
  }) {
    id
    name
    email
  }
}
```

#### Criar post
```graphql
mutation CreatePost {
  createPost(input: {
    title: "Meu Post GraphQL"
    content: "Conteúdo do post criado via GraphQL!"
    authorID: "1"
  }) {
    id
    title
    content
    author {
      name
      email
    }
  }
}
```

### GraphQL Playground

O **GraphQL Playground** está disponível em `http://localhost:8000/graphql` e oferece:

- ✅ **Interface interativa** para testar queries
- ✅ **Autocompletion** inteligente
- ✅ **Documentação automática** do schema
- ✅ **Histórico de queries**
- ✅ **Explorador de schema**

### Vantagens do GraphQL vs REST

| Aspecto | REST | GraphQL |
|---------|------|---------|
| **Flexibilidade** | Endpoints fixos | Query customizável |
| **Over-fetching** | Retorna dados fixos | Busca apenas campos solicitados |
| **Multiple requests** | Múltiplas requisições | Uma query, múltiplos recursos |
| **Versionamento** | Versões de API | Schema evolutivo |
| **Documentação** | Manual | Auto-gerada |

#### Exemplo Prático:

**REST - Múltiplas requisições:**
```bash
# 1. Buscar usuário
GET /users/1

# 2. Buscar posts do usuário  
GET /posts/author/1
```

**GraphQL - Uma única requisição:**
```graphql
query {
  user(id: "1") {
    name
    email
    posts {
      title
      content
    }
  }
}
```

### Configuração Técnica

O GraphQL foi implementado usando:

- **gqlgen**: Gerador de código GraphQL para Go
- **Field Resolvers**: Resolução automática de relacionamentos
- **Clean Architecture**: Reutiliza os mesmos usecases da API REST
- **Cache Integration**: Beneficia do mesmo sistema de cache Redis

## 🔌 Endpoints

### 🔍 Health Check
| Método | Endpoint | Descrição     |
|--------|----------|---------------|
| GET    | `/ping`  | Health check  |

### 🎯 GraphQL
| Método | Endpoint   | Descrição                    |
|--------|------------|------------------------------|
| POST   | `/graphql` | Endpoint GraphQL principal   |
| GET    | `/graphql` | GraphQL Playground (interface web) |

### 👥 Usuários
| Método | Endpoint     | Descrição              |
|--------|--------------|------------------------|
| GET    | `/users`     | Listar todos usuários  |
| GET    | `/users/:id` | Buscar usuário por ID  |
| POST   | `/users`     | Criar novo usuário     |

### 📝 Posts
| Método | Endpoint                  | Descrição                |
|--------|---------------------------|--------------------------|
| GET    | `/posts`                  | Listar todos posts       |
| GET    | `/posts/:id`              | Buscar post por ID       |
| POST   | `/posts`                  | Criar novo post          |
| PUT    | `/posts/:id`              | Atualizar post           |
| DELETE | `/posts/:id`              | Deletar post             |
| GET    | `/posts/author/:authorId` | Buscar posts por autor   |

## 📚 Exemplos de Uso

### Criar Usuário
```bash
curl -X POST http://localhost:8000/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@email.com",
    "password": "123456"
  }'
```

**Resposta:**
```json
{
  "message": "User created successfully",
  "data": {
    "id": 1,
    "name": "João Silva",
    "email": "joao@email.com"
  }
}
```

### Listar Usuários
```bash
curl http://localhost:8000/users
```

### Criar Post
```bash
curl -X POST http://localhost:8000/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Meu Primeiro Post",
    "content": "Este é o conteúdo do meu primeiro post!",
    "author_id": 1
  }'
```

**Resposta:**
```json
{
  "message": "Post created successfully",
  "data": {
    "id": 1,
    "created_at": "2025-10-04T17:13:09.953-03:00",
    "updated_at": "2025-10-04T17:13:09.953-03:00",
    "title": "Meu Primeiro Post",
    "content": "Este é o conteúdo do meu primeiro post!",
    "author_id": 1,
    "author": {
      "id": 1,
      "name": "João Silva",
      "email": "joao@email.com"
    }
  }
}
```

### Buscar Posts por Autor
```bash
curl http://localhost:8000/posts/author/1
```

### Atualizar Post
```bash
curl -X PUT http://localhost:8000/posts/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Post Atualizado",
    "content": "Conteúdo atualizado do post!"
  }'
```

### Deletar Post
```bash
curl -X DELETE http://localhost:8000/posts/1
```

## 🎯 Exemplos GraphQL

### Acessar GraphQL Playground
Abra no navegador: `http://localhost:8000/graphql`

### Query: Usuário com Posts
```graphql
query GetUserWithPosts {
  userWithPosts(id: "1") {
    id
    name
    email
    posts {
      id
      title
      content
      createdAt
    }
  }
}
```

**Resposta:**
```json
{
  "data": {
    "userWithPosts": {
      "id": "1",
      "name": "João Silva",
      "email": "joao@email.com",
      "posts": [
        {
          "id": "1",
          "title": "Meu Primeiro Post",
          "content": "Este é o conteúdo do meu primeiro post!",
          "createdAt": "2025-10-04T17:13:09.953-03:00"
        }
      ]
    }
  }
}
```

### Query: Post com Autor
```graphql
query GetPostWithAuthor {
  post(id: "1") {
    id
    title
    content
    author {
      id
      name
      email
    }
  }
}
```

### Mutation: Criar Usuário
```graphql
mutation CreateUser {
  createUser(input: {
    name: "Maria Santos"
    email: "maria@email.com"
    password: "123456"
  }) {
    id
    name
    email
  }
}
```

### Mutation: Criar Post
```graphql
mutation CreatePost {
  createPost(input: {
    title: "Post via GraphQL"
    content: "Este post foi criado usando GraphQL!"
    authorID: "1"
  }) {
    id
    title
    content
    author {
      name
      email
    }
  }
}
```

### Query Avançada: Todos os Posts com Autores
```graphql
query GetAllPostsWithAuthors {
  posts {
    id
    title
    content
    createdAt
    author {
      id
      name
      email
    }
  }
}
```

### Utilizando curl com GraphQL
```bash
# Query via curl
curl -X POST http://localhost:8000/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { users { id name email } }"
  }'

# Mutation via curl
curl -X POST http://localhost:8000/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { createUser(input: { name: \"Teste\", email: \"teste@email.com\", password: \"123456\" }) { id name email } }"
  }'
```

## 🔒 Segurança

### Hash de Senhas
- ✅ **bcrypt**: Senhas são hasheadas usando bcrypt com salt automático
- ✅ **Validação**: Senhas devem ter pelo menos 6 caracteres
- ✅ **Ocultação**: Senhas nunca são retornadas nas responses da API
- ✅ **Verificação**: Método `VerifyPassword` para autenticação

### Implementação de Segurança
```go
// As senhas são automaticamente hasheadas antes de salvar
func (u *userUsecase) CreateUser(user *model.User) error {
    // Validações...
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        return errors.New("failed to hash password")
    }
    user.Password = string(hashedPassword)
    return u.repo.Create(user)
}

// Verificação de senha
func (u *userUsecase) VerifyPassword(user *model.User, password string) error {
    return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}
```

### Responses Seguras
```go
// UserResponse não inclui senha
type UserResponse struct {
    ID    uint   `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

## 🔧 Funcionalidades

### ✅ Implementadas
- ✅ CRUD completo para usuários
- ✅ CRUD completo para posts
- ✅ Relacionamentos entre usuários e posts
- ✅ Validações de regras de negócio
- ✅ Auto-migration das tabelas
- ✅ Injeção de dependências
- ✅ Tratamento de erros
- ✅ Soft delete (GORM)
- ✅ Preload de relacionamentos
- ✅ **Hash de senhas com bcrypt**
- ✅ **Validação de senhas (mín. 6 caracteres)**
- ✅ **Ocultação de senhas nas responses**
- ✅ **Método de verificação de senha**
- ✅ **Cache Redis para otimização de performance**
- ✅ **Invalidação inteligente de cache**
- ✅ **Fallback graceful sem Redis**
- ✅ **API GraphQL completa**
- ✅ **Field Resolvers automáticos**
- ✅ **GraphQL Playground integrado**
- ✅ **Queries combinadas (user + posts)**
- ✅ **Mutations GraphQL**
- ✅ **Schema flexível e tipado**

### 🔄 Futuras Implementações
- 🔄 Autenticação JWT
- 🔄 Middleware de autorização
- 🔄 Testes unitários
- 🔄 Documentação Swagger
- 🔄 GraphQL Subscriptions (real-time)
- 🔄 GraphQL Mutations avançadas (update/delete)