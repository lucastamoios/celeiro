# Documentação executável da API

Last updated: 2026-09-01

## Context

O Celeiro possui documentação arquitetural e uma coleção Postman parcial, mas não tem um contrato completo que descreva parâmetros, corpos, respostas, erros e autenticação de todas as rotas. Isso dificulta alterar a API com segurança e reutilizá-la em clientes, automações e um futuro MCP.

## Requirements

1. O repositório mantém um contrato OpenAPI versionado como fonte de verdade consumível por humanos e ferramentas.
2. O contrato cobre toda combinação de método e caminho registrada pelo roteador HTTP do Celeiro, exceto rotas automáticas de `OPTIONS`.
3. Cada operação possui `operationId` único e estável, resumo, grupo funcional e respostas possíveis.
4. Rotas públicas não exigem sessão; rotas protegidas documentam `Authorization: Bearer <token>`; rotas financeiras também exigem `X-Active-Organization`.
5. Parâmetros de caminho, consulta e cabeçalho são documentados com obrigatoriedade, tipos, limites e formatos observados no código.
6. Corpos JSON, formulários multipart e webhooks documentam os campos aceitos, obrigatoriedade e tipos.
7. Respostas normais representam o envelope real `{status, data}` e erros representam `{status, code, message}`.
8. Entidades financeiras e de conta reutilizadas por várias operações são definidas como schemas compartilhados, incluindo enums, campos opcionais e formatos de data.
9. Operações de maior uso possuem exemplos suficientes para permitir uma primeira chamada sem consultar o código-fonte.
10. Um teste automatizado valida a estrutura e as referências do OpenAPI.
11. Um teste automatizado falha quando uma rota do Chi não está documentada ou quando o contrato declara uma operação inexistente.
12. A documentação principal aponta para o contrato, explica autenticação, seleção de organização e como executar sua validação.
13. A introdução da documentação não altera o comportamento em produção nem adiciona validação de requisições em tempo de execução.

