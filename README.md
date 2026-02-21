# Cat Memcached Manager

Uma interface web moderna e eficiente para gerenciar instâncias de Memcached. Este projeto permite visualizar, criar, editar e excluir chaves do seu servidor Memcached de forma intuitiva.

## 🚀 Funcionalidades

- **Conexão Flexível**: Conecte-se a qualquer instância do Memcached via endereço IP/Host.
- **Gerenciamento de Chaves (CRUD)**:
  - Listagem de chaves em tempo real.
  - Criação de novas chaves com valores em formato texto ou JSON.
  - Edição de valores existentes.
  - Exclusão de chaves com confirmação.
- **Busca e Filtro**: Filtre rapidamente a lista de chaves pelo nome.
- **Interface Responsiva**: Design moderno que se adapta a dispositivos móveis e desktops.
- **Notificações em Tempo Real**: Feedback imediato para todas as operações.

## 🛠️ Pré-requisitos

Para rodar este projeto, você precisará de:
- [Go](https://go.dev/doc/install) (versão 1.25.5 ou superior recomendada)
- [Docker](https://docs.docker.com/get-docker/) e [Docker Compose](https://docs.docker.com/compose/install/) (opcional, para rodar o Memcached localmente)

## 💻 Como Rodar Localmente

### 1. Clonar o Repositório
```bash
git clone https://github.com/betobrandaojr/cat-memcached-manager.git
cd cat-memcached-manager
```

### 2. Configurar o Ambiente
Crie um arquivo `.env` baseado no `.env.dev`:
```bash
cp .env.dev .env
```
O arquivo `.env` permite configurar a porta do servidor e tempos de cache.

### 3. Iniciar o Memcached (Docker)
Se você não tiver um servidor Memcached rodando, use o Docker Compose incluso:
```bash
docker-compose up -d
```
Isso iniciará um servidor Memcached na porta padrão `11211`.

### 4. Rodar a Aplicação
```bash
go run cmd/server/main.go
```
O servidor estará disponível em [http://localhost:8080](http://localhost:8080).

## 📖 Manual de Uso

### Conexão
Ao abrir a aplicação, insira o endereço do seu servidor Memcached (ex: `127.0.0.1:11211`) e clique em **Connect**.

### Dashboard
- **Key List**: Visualiza todas as chaves carregadas do servidor.
- **Search**: Utilize a barra de busca no topo para filtrar chaves específicas.
- **Create Key**: Clique no botão `+` ou no link lateral para adicionar uma nova chave. Você pode definir a chave, o valor e o tempo de expiração (em segundos).

### Gerenciando Chaves
- **Editar**: Clique no botão `Edit` ao lado de uma chave para alterar seu valor.
- **Excluir**: Clique no botão `Delete` e confirme para remover a chave permanentemente.

### Desconexão
Clique em **Disconnect** na barra lateral para encerrar a sessão atual e retornar à tela de login.

---
🚀 Desenvolvido por [betobrandaojr](https://github.com/betobrandaojr)
