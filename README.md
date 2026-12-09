# Gerenciamento de Clientes

Projeto desenvolvido em **Go** com o objetivo de praticar organização de código, separação de responsabilidades e construção de uma aplicação utilizando uma arquitetura em camadas.

A aplicação simula um sistema de gerenciamento de clientes, com operações de cadastro, consulta, atualização e inativação.

## Objetivos

- Praticar a organização de projetos em Go.
- Trabalhar com structs, interfaces, métodos e ponteiros.
- Aplicar separação de responsabilidades.
- Utilizar interfaces para desacoplar implementações.
- Aplicar injeção de dependência.
- Desenvolver uma estrutura que permita evoluir a aplicação futuramente.

## Estrutura do projeto

```text
gerenciamento-clientes/
│
├── main.go
├── go.mod
│
├── models/
│   └── cliente.go
│
├── repository/
│   ├── cliente_repository.go
│   └── cliente_repository_memoria.go
│
└── service/
    └── cliente_service.go
```

## Organização e responsabilidades

### `models`

Define as estruturas de dados utilizadas pela aplicação.

Atualmente, contém:

- `Cliente`: representa um cliente.
- `Endereco`: armazena informações de endereço.
- `Contato`: armazena e-mail e telefones.

### `repository`

Responsável pelo acesso e armazenamento dos dados.

- `cliente_repository.go`: define a interface `ClienteRepository`, estabelecendo o contrato das operações disponíveis.
- `cliente_repository_memoria.go`: implementa a interface utilizando um `map` para armazenar os clientes em memória.

Operações definidas:

- Cadastrar cliente.
- Buscar cliente por ID.
- Buscar cliente por nome.
- Atualizar e-mail.
- Inativar cliente.
- Listar clientes ativos.

### `service`

Camada responsável pelas regras de negócio da aplicação.

O `ClienteService` recebe uma implementação de `ClienteRepository` por meio de injeção de dependência.

Essa abordagem permite que o service utilize diferentes implementações de armazenamento sem depender diretamente de uma estrutura específica.

**Observação:** as regras de negócio ainda estão em desenvolvimento.

### `main.go`

Ponto de entrada da aplicação.

Responsável por inicializar o repositório, criar o service e conectar as dependências.

## Conceitos de Go praticados

- Structs e composição de estruturas.
- Interfaces e implementação implícita.
- Ponteiros.
- Maps e slices.
- Métodos associados a structs.
- Construtores utilizando funções.
- Pacotes e organização de código.
- Injeção de dependência.

## Tecnologias

- Go
- Armazenamento em memória (`map`)

## Como executar

Clone o repositório e acesse a pasta do projeto.

Execute:

```bash
go mod tidy
go run .
```

Para formatar os arquivos:

```bash
go fmt ./...
```

Para executar os testes:

```bash
go test ./...
```

## Próximos passos

- Implementar as regras de negócio no service.
- Adicionar validações de cadastro.
- Implementar testes unitários.
- Melhorar o tratamento de erros.
- Evoluir o armazenamento em memória para um banco de dados.
