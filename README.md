# Sistema de Notificações

API REST em Go para gerenciamento e envio de notificações através de múltiplos canais (Email, SMS e Push). O sistema implementa arquitetura limpa com retry automático e suporte a diferentes estratégias de envio.

## 🚀 Funcionalidades

- **Criação de notificações** com suporte a múltiplos tipos (Email, SMS, Push)
- **Envio automático** com retry e backoff exponencial
- **Múltiplos canais** de notificação através do Strategy Pattern
- **Arquitetura limpa** com separação clara de responsabilidades
- **Inversão de dependência** para facilitar testes e manutenção

## 📋 Pré-requisitos

- Go 1.24 ou superior
- Git (para clonar o repositório)

## 🛠️ Instalação

Clone o repositório e instale as dependências:

```bash
git clone <url-do-repositorio>
cd go_notification_api
go mod download
```

## ▶️ Como executar

Execute o servidor:

```bash
go run main.go
```

O servidor estará disponível em `http://localhost:3000`

## 📡 Endpoints

### Criar Notificação

Cria uma nova notificação no sistema.

**POST** `/api/notifications`

**Request Body:**
```json
{
  "type": "email",
  "title": "Bem-vindo",
  "message": "Obrigado por se cadastrar!"
}
```

**Response (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Tipos de notificação suportados:**
- `email` - Notificação por email
- `sms` - Notificação por SMS
- `push` - Notificação push

### Enviar Notificação

Envia uma notificação criada anteriormente. O sistema tenta até 3 vezes com backoff exponencial em caso de falha.

**POST** `/api/notifications/send`

**Request Body:**
```json
{
  "notification_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Notification sent successfully on attempt 2"
}
```

**Response em caso de falha:**
```json
{
  "success": false,
  "message": "Notification failed after 3 attempts"
}
```

## 🏗️ Arquitetura

O projeto segue os princípios de Clean Architecture, organizando o código em camadas bem definidas:

```
.
├── domain/              # Camada de domínio (regras de negócio)
│   ├── entity/         # Entidades do domínio
│   ├── repository/     # Interfaces de repositório
│   └── service/        # Interfaces de serviços
├── usecase/            # Casos de uso (lógica de aplicação)
├── infrastructure/     # Implementações concretas
│   ├── adapter/        # Adaptadores HTTP
│   ├── notifier/       # Implementações dos notificadores
│   └── repository/     # Implementação do repositório
└── main.go            # Ponto de entrada da aplicação
```

### Princípios aplicados

- **Inversão de Dependência**: As camadas internas (domain, usecase) não dependem das externas (infrastructure)
- **Strategy Pattern**: Diferentes tipos de notificação são tratados através de uma interface comum
- **Separação de Responsabilidades**: Cada camada tem uma responsabilidade bem definida

## 🔄 Fluxo de funcionamento

1. **Criação**: Uma notificação é criada e armazenada com status `pending`
2. **Envio**: O sistema busca a notificação e seleciona o notificador apropriado baseado no tipo
3. **Retry**: Em caso de falha, o sistema tenta novamente até 3 vezes com intervalos crescentes (100ms, 200ms, 400ms)
4. **Atualização**: O status da notificação é atualizado para `sent` ou `failed` conforme o resultado

## 🧪 Exemplos de uso

### Criar e enviar uma notificação por email

```bash
# Criar notificação
curl -X POST http://localhost:3000/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "title": "Confirmação de pedido",
    "message": "Seu pedido #1234 foi confirmado!"
  }'

# Resposta: {"id": "abc-123-def-456"}

# Enviar notificação
curl -X POST http://localhost:3000/api/notifications/send \
  -H "Content-Type: application/json" \
  -d '{
    "notification_id": "abc-123-def-456"
  }'
```

### Criar notificação SMS

```bash
curl -X POST http://localhost:3000/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sms",
    "title": "Código de verificação",
    "message": "Seu código é 123456"
  }'
```

## 📦 Dependências

- **chi/v5**: Router HTTP leve e rápido
- **google/uuid**: Geração de IDs únicos para notificações

## 🔧 Desenvolvimento

O repositório atual utiliza armazenamento em memória. Para produção, você pode facilmente substituir a implementação do repositório por uma solução persistente (banco de dados) sem alterar o código das camadas superiores, graças à inversão de dependência.

Os notificadores são implementações mock que simulam falhas aleatórias para demonstrar o mecanismo de retry. Em um ambiente real, você substituiria essas implementações por integrações reais com serviços de email, SMS e push.

## 📝 Notas

- O sistema atual armazena notificações em memória (não persiste entre reinicializações)
- Os notificadores são mocks que simulam falhas para testar o retry
- O backoff exponencial ajuda a evitar sobrecarga em serviços externos

