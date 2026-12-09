# Projeto CI/CD — API de alunos

Projeto de estudos de integração contínua, desenvolvido a partir de uma aplicação disponibilizada pela **Alura** durante o curso. A proposta é usar uma API em Go como base para praticar execução em containers, configuração de ambiente e testes automatizados.

O código-base foi fornecido pela Alura. Este repositório reúne esse material e as adaptações realizadas durante os estudos. Os créditos e o link da fonte estão na seção [Origem e créditos](#origem-e-créditos).

## Sobre a aplicação

A aplicação permite cadastrar, listar, consultar, editar e excluir alunos, com persistência em PostgreSQL. Também inclui uma página HTML para visualizar a lista de alunos.

Os dados de cada aluno incluem:

- Nome obrigatório.
- RG com 9 dígitos numéricos.
- CPF com 11 dígitos numéricos.

A validação atual verifica o formato desses campos; não verifica os dígitos verificadores do CPF.

## Tecnologias

- **Go** — linguagem da aplicação; o container utiliza a versão 1.22.
- **Gin** — rotas e respostas HTTP.
- **GORM** — acesso ao banco e criação automática da estrutura de dados.
- **PostgreSQL 18** — banco de dados.
- **Docker e Docker Compose** — execução do ambiente.
- **Testify e httptest** — asserções e testes dos handlers HTTP.

## Como executar

### Pré-requisitos

- Git, para clonar o repositório.
- Docker com Docker Compose disponível e em execução.
- Porta `8080` livre na máquina.

Não é necessário instalar Go ou PostgreSQL na máquina para executar pelo Compose.

### Iniciar o ambiente

```sh
git clone https://github.com/MateusJorda0/Projeto-CICD.git
cd Projeto-CICD
docker compose up -d
```

Na primeira execução, o Go baixa as dependências e compila a aplicação. O serviço da API é iniciado depois que o healthcheck do PostgreSQL indica que o banco está disponível.

Para acompanhar a inicialização:

```sh
docker compose logs -f
```

A aplicação fica disponível em:

- Lista de alunos em JSON: <http://localhost:8080/alunos>
- Página HTML: <http://localhost:8080/index>

### Comandos úteis

```sh
# Consultar o estado dos containers
docker compose ps -a

# Acompanhar apenas os logs da aplicação
docker compose logs -f app

# Reiniciar a aplicação após alterar o código Go
docker compose restart app

# Encerrar e remover os containers e a rede do projeto
docker compose down
```

O código é montado no container por um volume. Como a execução usa `go run main.go`, é necessário reiniciar o serviço `app` para recompilar após alterações.

## Configuração do banco

As variáveis abaixo são definidas no serviço `app` do arquivo `docker-compose.yml` e lidas por `database/db.go`:

| Variável | Valor no ambiente local | Finalidade |
| --- | --- | --- |
| `DB_HOST` | `postgres` | Nome do serviço do banco na rede do Compose |
| `DB_USER` | `root` | Usuário do banco |
| `DB_PASSWORD` | `root` | Senha do banco |
| `DB_NAME` | `root` | Nome do banco |
| `DB_PORT` | `5432` | Porta interna do PostgreSQL |

As credenciais são destinadas ao ambiente local de estudos. No serviço `postgres`, a inicialização usa `POSTGRES_USER`, `POSTGRES_PASSWORD` e `POSTGRES_DB`.

Os dados são persistidos na pasta local `postgres-data`, montada em `/var/lib/postgresql` no container. Essa pasta está no `.gitignore` e é preservada ao executar `docker compose down`.

Ao iniciar, a aplicação executa `AutoMigrate` do GORM para criar ou ajustar a estrutura do modelo `Aluno`.

## Rotas principais

| Método | Rota | Descrição |
| --- | --- | --- |
| `GET` | `/alunos` | Lista os alunos |
| `GET` | `/alunos/:id` | Consulta um aluno pelo ID |
| `GET` | `/alunos/cpf/:cpf` | Consulta um aluno pelo CPF |
| `POST` | `/alunos` | Cadastra um aluno |
| `PATCH` | `/alunos/:id` | Edita os dados de um aluno |
| `DELETE` | `/alunos/:id` | Exclui um aluno |
| `GET` | `/index` | Exibe a página HTML de alunos |
| `GET` | `/:nome` | Retorna uma saudação com o nome informado |

### Exemplo de cadastro

Envie uma requisição `POST` para `http://localhost:8080/alunos`, com o cabeçalho `Content-Type: application/json` e o corpo:

```json
{
  "nome": "Aluno de Exemplo",
  "rg": "123456789",
  "cpf": "12345678901"
}
```

Os números acima são dados fictícios para demonstração. Para editar, envie os campos `nome`, `rg` e `cpf` com valores válidos para a rota `PATCH /alunos/:id`.

## Testes automatizados

Com os serviços em execução, rode:

```sh
docker compose exec app go test -v ./...
```

O comando usa o Go e as variáveis de ambiente já configurados no container. Os testes cobrem saudação, listagem, busca por ID, busca por CPF, edição e exclusão.

Os testes de alunos acessam o PostgreSQL e criam, alteram ou excluem registros de teste. Execute-os no banco local de desenvolvimento.

## Estrutura do projeto

```text
.
├── assets/             # Estilos das páginas HTML
├── controllers/        # Handlers das requisições HTTP
├── database/           # Conexão e migração do banco
├── models/             # Modelo de aluno e validações
├── routes/             # Definição das rotas
├── templates/          # Páginas HTML
├── docker-compose.yml  # Serviços da aplicação e do banco
├── go.mod              # Módulo e dependências Go
├── go.sum              # Verificação das dependências
├── main.go             # Inicialização da aplicação
└── main_test.go        # Testes automatizados
```

## Origem e créditos

Este projeto foi desenvolvido para fins de estudo, com base em um repositório disponibilizado pela **Alura durante o curso de integração contínua**.

**Repositório original:** [alura-cursos/3983-integracao-continua](https://github.com/alura-cursos/3983-integracao-continua).

Os créditos pelo código e pelos materiais originais são da Alura e de seus respectivos autores. As adaptações presentes neste repositório fazem parte do acompanhamento do curso e da prática dos conteúdos estudados.

Este repositório é um registro pessoal de aprendizado e não representa um produto oficial da Alura. A atribuição acima reconhece a origem do material e não substitui os termos de uso ou a licença aplicável ao conteúdo original.
