# Documentação executável da API - Design

Last updated: 2026-09-01
Requirements: docs/requirements/api-documentation.md

## Context

As rotas são registradas manualmente com Chi em `backend/internal/web/router.go`. Handlers usam structs Go nomeadas e anônimas, e todas as respostas comuns passam por `responses.APIResponse`. A documentação arquitetural atual resume recursos, mas não é um contrato e já contém referência a rotas removidas.

## Decisions

### D1: OpenAPI 3.1.2 será o contrato externo

**Addresses:** REQ 1, 3, 5, 6, 7, 8, 9
**Decision:** O contrato canônico ficará em `backend/docs/openapi.yaml` e usará OpenAPI 3.1.2. Essa versão alinha schemas com JSON Schema 2020-12 e possui suporte maduro nas ferramentas escolhidas. O arquivo será escrito em termos do protocolo HTTP observado, não das estruturas internas de persistência.
**Trade-offs:** Gerar o contrato integralmente a partir dos handlers exigiria antes substituir muitos corpos anônimos e acoplar roteamento a uma biblioteca de geração. Um contrato explícito entrega cobertura agora; o teste de reconciliação limita sua divergência.

### D2: Roteador e contrato serão reconciliados em teste

**Addresses:** REQ 2, 10, 11, 13
**Decision:** Um teste constrói o roteador real, percorre suas rotas com `chi.Walk`, normaliza caminhos e compara o conjunto método+caminho ao conjunto de operações do OpenAPI. O mesmo teste carrega e valida o documento e suas referências com `kin-openapi`.
**Trade-offs:** A comparação garante presença, ausência e validade estrutural, mas não consegue provar automaticamente que cada campo descrito corresponde ao handler. Para isso, os schemas serão revisados contra os tipos e decodificadores atuais e poderão sustentar testes de requisição/resposta posteriores.

### D3: Segurança será composta por sessão e organização

**Addresses:** REQ 4, 12
**Decision:** `bearerAuth` representa o token de sessão. `activeOrganization` representa `X-Active-Organization`. Operações financeiras exigem os dois; operações protegidas fora de `/financial` exigem somente sessão; convites públicos, autenticação e webhook não herdam segurança global.
**Trade-offs:** O cabeçalho de organização é modelado como `apiKey` porque é exigido em todas as operações financeiras, embora identifique contexto e não seja uma credencial independente. A descrição deixa essa diferença explícita.

### D4: Respostas usarão envelopes reutilizáveis

**Addresses:** REQ 7, 8
**Decision:** Cada resposta de sucesso declara o `status` e o tipo concreto de `data`. Erros compartilham `ErrorResponse`, com respostas comuns reutilizadas para 400, 401, 403, 404, 409 e 500. Operações que hoje retornam mensagens dentro de `data` manterão esse formato real.

### D5: O primeiro incremento não serve uma UI em produção

**Addresses:** REQ 12, 13
**Decision:** O YAML versionado, a validação automatizada e as instruções locais formam o primeiro incremento. Swagger UI, ReDoc hospedado, geração de SDK e validação em middleware ficam fora do escopo até existir um consumidor que justifique dependências e exposição adicionais.

## Traceability

| Requirement | Decisions |
|-------------|-----------|
| REQ 1 | D1 |
| REQ 2 | D2 |
| REQ 3 | D1 |
| REQ 4 | D3 |
| REQ 5 | D1 |
| REQ 6 | D1 |
| REQ 7 | D1, D4 |
| REQ 8 | D1, D4 |
| REQ 9 | D1 |
| REQ 10 | D2 |
| REQ 11 | D2 |
| REQ 12 | D3, D5 |
| REQ 13 | D2, D5 |

