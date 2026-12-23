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

### Tokens de API para agentes

Um token de API substitui o token de sessão nas rotas `/financial/*`. Ele fica
preso a uma organização, tem escopos e pode ser revogado sem encerrar sessões.

```bash
curl -sS -X POST http://localhost:9090/accounts/api-tokens \
  -H 'Authorization: Bearer <session-token>' \
  -H 'X-Active-Organization: <organization-id>' \
  -H 'Content-Type: application/json' \
  --data '{"name":"Muse","scopes":["financial:read","financial:write"]}'
```

- O campo `token` aparece somente nessa resposta. O banco guarda apenas o hash.
- `GET` exige `financial:read`; os demais métodos exigem `financial:write`. Um
  escopo não inclui o outro.
- Fora de `/financial/*`, o token recebe 403 `API_TOKEN_ROUTE_FORBIDDEN`. Assim,
  um token não consegue criar nem revogar tokens.
- O token deixa de funcionar quando é revogado ou quando o usuário sai da organização.
- `GET /accounts/api-tokens` lista os tokens ativos e `DELETE /accounts/api-tokens/{id}` revoga.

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

Para verificar uma alteração, use `GET /financial/transactions/{id}`. A rota
retorna 404 quando a transação não pertence à organização ativa.

### Exemplo: buscar transações em todas as contas

`GET /financial/transactions` combina os filtros com AND: `from`, `to`,
`category_id`, `account_id`, `tag_id`, `q`, `min_amount`, `max_amount`,
`is_ignored`, `needs_review`, `limit` (padrão 100, máximo 1000) e `offset`.

```bash
curl -sS 'http://localhost:9090/financial/transactions?from=2026-11-01&to=2026-11-30&q=anthropic&is_ignored=false' \
  -H 'Authorization: Bearer <session-token>' \
  -H 'X-Active-Organization: <organization-id>'
```

`q` procura na descrição, na descrição original e no `ofx_memo`. Os valores são
comparados em módulo. As datas são inclusivas. Um filtro malformado retorna 400
`INVALID_FORMAT`, para que um erro de digitação não amplie o resultado.

### Exemplo: atualizar transações em lote

```bash
curl -sS -X POST http://localhost:9090/financial/transactions/bulk-update \
  -H 'Authorization: Bearer <session-token>' \
  -H 'X-Active-Organization: <organization-id>' \
  -H 'Content-Type: application/json' \
  --data '{"items":[{"transaction_id":123,"category_id":12,"tag_ids":[4]},{"transaction_id":124,"is_ignored":true}]}'
```

O lote aceita de 1 a 500 itens. Cada item é aplicado por inteiro ou não é
aplicado, sem afetar os demais. A resposta é 200 mesmo com itens inválidos:
confira `error_count` e o `error.code` de cada item em `results`. Quando
presente, `tag_ids` substitui as tags da transação; uma lista vazia remove todas.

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

