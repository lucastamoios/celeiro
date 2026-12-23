# Plan: Documentação executável da API

Created: 2026-09-01
Status: completed

## Scope

**Requirements:** docs/requirements/api-documentation.md (items 1-13)
**Design:** docs/design/api-documentation.md (decisions D1-D5)

**Goal:** Criar um contrato OpenAPI completo, navegável por ferramentas e protegido contra divergência das rotas reais do Celeiro.

### Task 1: Validade e cobertura rota a rota

**Implements:** REQ 2, 3, 10, 11, 13; D2

- [x] Adicionar `kin-openapi` como dependência de teste.
- [x] Escrever `TestOpenAPIContract_IsValid`.
- [x] Escrever `TestOpenAPIContract_CoversRegisteredRoutes`.
- [x] Executar os testes e confirmar RED pela ausência do contrato.

### Task 2: Contrato base, segurança e envelopes

**Implements:** REQ 1, 3, 4, 7, 8; D1, D3, D4

- [x] Criar metadados, servidores, tags e esquemas de segurança.
- [x] Definir envelopes de sucesso e erro reutilizáveis.
- [x] Documentar autenticação, contas, organizações, convites, backoffice e webhook.
- [x] Executar a validação e corrigir referências ou operações inválidas.

### Task 3: Domínio financeiro completo

**Implements:** REQ 2, 5, 6, 8, 9; D1, D4

- [x] Documentar categorias, contas e integrações Pluggy.
- [x] Documentar transações e importação OFX.
- [x] Documentar orçamentos, ritmo e fechamento mensal.
- [x] Documentar entradas planejadas, snapshots e planejamento de renda.
- [x] Documentar padrões, metas, sincronização Amazon e tags.
- [x] Fazer o teste de cobertura passar sem operações genéricas sem schema.

### Task 4: Uso e reconciliação documental

**Implements:** REQ 9, 12, 13; D5

- [x] Adicionar guia da API com autenticação, exemplos e comandos de validação.
- [x] Atualizar os índices e remover afirmações de rotas obsoletas.
- [x] Executar testes direcionados e suíte Go completa.
- [x] Revisar o diff e marcar este plano como concluído somente após a validação final.
