# Go API - Makefile
# Sistema de Posts e Usuarios com REST + GraphQL
# Compativel com Windows, Linux e macOS

.PHONY: help run build clean deps setup graphql-gen

# Variaveis
BINARY_NAME=api-go
MAIN_PATH=./cmd/main.go
BUILD_DIR=./bin

# Detectar sistema operacional
ifeq ($(OS),Windows_NT)
    # Windows
    SHELL := cmd.exe
    RM_CMD = if exist "$(BUILD_DIR)" rmdir /s /q "$(BUILD_DIR)"
    MKDIR_CMD = if not exist "$(BUILD_DIR)" mkdir "$(BUILD_DIR)"
    BINARY_EXT = .exe
    NULL_DEVICE = NUL
    GQLGEN_CHECK = where gqlgen >$(NULL_DEVICE) 2>&1
else
    # Unix (Linux/macOS)
    RM_CMD = rm -rf $(BUILD_DIR)
    MKDIR_CMD = mkdir -p $(BUILD_DIR)
    BINARY_EXT = 
    NULL_DEVICE = /dev/null
    GQLGEN_CHECK = command -v gqlgen > $(NULL_DEVICE)
endif

## help: Mostra os comandos disponiveis
help:
	@echo ""
	@echo "Go API - Sistema de Posts e Usuarios"
	@echo "====================================="
	@echo ""
	@echo "Comandos disponiveis:"
	@echo ""
	@echo "  make run         - Executa a aplicacao"
	@echo "  make build       - Compila a aplicacao"
	@echo "  make deps        - Instala dependencias"
	@echo "  make graphql-gen - Regenera codigo GraphQL"
	@echo "  make setup       - Setup completo do projeto"
	@echo "  make clean       - Limpa arquivos gerados"
	@echo "  make help        - Mostra esta ajuda"
	@echo ""

## run: Executa a aplicacao
run:
	@echo "Executando aplicacao..."
	@echo "API REST: http://localhost:8000"
	@echo "GraphQL: http://localhost:8000/graphql"
	@echo ""
	@cd cmd && go run main.go

## build: Compila a aplicacao
build:
	@echo "Compilando aplicacao..."
	@$(MKDIR_CMD)
	@go build -o "$(BUILD_DIR)/$(BINARY_NAME)$(BINARY_EXT)" $(MAIN_PATH)
	@echo "Compilacao concluida: $(BUILD_DIR)/$(BINARY_NAME)$(BINARY_EXT)"

## deps: Instala/atualiza dependencias
deps:
	@echo "Instalando dependencias..."
	@go mod download
	@go mod tidy
	@echo "Dependencias atualizadas"

## graphql-gen: Regenera codigo GraphQL
graphql-gen:
	@echo "Regenerando codigo GraphQL..."
ifeq ($(OS),Windows_NT)
	@go install github.com/99designs/gqlgen@latest
	@gqlgen generate
else
	@if $(GQLGEN_CHECK); then \
		gqlgen generate; \
	else \
		echo "Instalando gqlgen..."; \
		go install github.com/99designs/gqlgen@latest; \
		gqlgen generate; \
	fi
endif
	@echo "GraphQL regenerado com sucesso"

## setup: Setup completo do projeto
setup: deps graphql-gen
	@echo "Setup do projeto concluido!"
	@echo ""
	@echo "Proximos passos:"
	@echo "1. Configure o MySQL (crie o banco de dados 'api_go')"
	@echo "2. Configure o Redis (opcional)"
	@echo "3. Execute: make run"
	@echo ""

## clean: Limpa arquivos gerados
clean:
	@echo "Limpando arquivos..."
	@$(RM_CMD)
	@go clean
	@echo "Limpeza concluida"

# Comando padrao
.DEFAULT_GOAL := help