# API HTTP do Celeiro

Last updated: 2026-10-20

O contrato canônico da API está em [`backend/docs/openapi.yaml`](../backend/docs/openapi.yaml). Ele usa OpenAPI 3.1.2 e descreve todas as rotas registradas pelo backend, seus parâmetros, corpos, respostas, schemas e requisitos de segurança.

## URL local

```text
http://localhost:9090
```

## Envelope de resposta

Uma resposta normal contém o status HTTP e os dados concretos da operação:

```json
{
  "status": 200,
  "data": {}
}
```

Erros usam um contrato diferente:

```json
{
  "status": 400,
  "code": "INVALID_REQUEST_BODY",
  "message": "Invalid request body"
}
```

## Autenticação

Rotas protegidas recebem o token de sessão retornado pelo login:

```http
Authorization: Bearer <session-token>
```

Todas as rotas sob `/financial` também exigem a organização ativa:

```http
X-Active-Organization: <organization-id>
```

O cabeçalho seleciona o contexto organizacional; ele não concede acesso por si próprio. O middleware confirma que a sessão pertence à organização indicada.

### Exemplo: login com senha

```bash
curl -sS http://localhost:9090/auth/password/ \
  -H 'Content-Type: application/json' \
  --data '{"email":"usuario@example.com","password":"sua-senha"}'
```

O token está em `data.session_token` no envelope de sucesso:

```bash
session_token=$(curl -sS http://localhost:9090/auth/password/ \
  -H 'Content-Type: application/json' \
  --data '{"email":"usuario@example.com","password":"sua-senha"}' \
  | jq -r '.data.session_token')
```

### Exemplo: listar categorias

```bash
curl -sS http://localhost:9090/financial/categories \
  -H 'Authorization: Bearer <session-token>' \
  -H 'X-Active-Organization: <organization-id>'
```

### Exemplo: listar e atualizar transações

```bash
curl -sS 'http://localhost:9090/financial/accounts/3/transactions?limit=3000&offset=0' \
  -H 'Authorization: Bearer <session-token>' \
  -H 'X-Active-Organization: <organization-id>'

curl -sS -X PATCH http://localhost:9090/financial/accounts/3/transactions/123 \
  -H 'Authorization: Bearer <session-token>' \
  -H 'X-Active-Organization: <organization-id>' \
  -H 'Content-Type: application/json' \
  --data '{"category_id":12}'
```

A rota individual aceita `PATCH`, mas não oferece `GET`. Para verificar uma
alteração, liste novamente as transações da conta e selecione o
`transaction_id` desejado.

## Compatibilidade de nomes

O contrato registra os nomes realmente emitidos hoje. DTOs financeiros mais antigos usam PascalCase, por exemplo `AccountID`, `CategoryBudgetID` e `PlannedEntryID`. Entidades mais novas, como transações, padrões, metas e tags, usam snake_case. Uma eventual padronização é uma mudança de contrato e deve ter estratégia explícita de compatibilidade.

## Validação

O teste carrega e valida o OpenAPI, exige `operationId` único e compara as operações com o roteador real:

```bash
cd backend
GOCACHE=/tmp/celeiro-openapi-go-cache go test ./internal/web -run 'TestOpenAPIContract_' -count=1
```

Ao adicionar, remover ou renomear uma rota, atualize no mesmo change set:

1. `backend/internal/web/router.go` e seu handler;
2. `backend/docs/openapi.yaml`;
3. testes de comportamento da operação;
4. clientes afetados.

O teste de cobertura falha tanto para rota sem documentação quanto para operação documentada que não existe no Chi.

