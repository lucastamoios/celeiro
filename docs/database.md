# Database Schema

## Quick Reference (AI)

**Primary tables by domain:**

| Domain | Tables |
|--------|--------|
| Auth | `users`, `organizations`, `user_organizations`, `roles`, `api_tokens` |
| Accounts | `accounts` |
| Transactions | `transactions`, `transaction_tags` |
| Categories | `categories` (includes `is_controllable`) |
| Budgets | `category_budgets`, `monthly_snapshots` |
| Planning | `planned_entries`, `planned_entry_statuses`, `planned_entry_tags` |
| Patterns | `patterns` |
| Tags | `tags`, `transaction_tags`, `planned_entry_tags` |
| Savings | `savings_goals` |
| Tags | `tags`, `transaction_tags` |

**Key constraints:**
- `(account_id, ofx_fitid)` unique - prevents OFX duplicates
- All financial tables scoped by `user_id` + `organization_id`
- `original_description` immutable - use for pattern matching

## Entity Relationships

```mermaid
erDiagram
    users ||--o{ user_organizations : "belongs to"
    organizations ||--o{ user_organizations : "has members"
    organizations ||--o{ organization_invites : "pending invites"
    roles ||--o{ user_organizations : "defines access"

    users ||--o{ accounts : owns
    organizations ||--o{ accounts : contains
    accounts ||--o{ transactions : has

    transactions }o--o| categories : "classified by"
    transactions }o--o| savings_goals : "contributes to"
    transactions ||--o{ transaction_tags : has
    tags ||--o{ transaction_tags : "applied to"

    categories ||--o{ category_budgets : "budgeted per month"
    categories ||--o{ planned_entries : "expected expenses"
    categories ||--o{ patterns : "matched by"

    planned_entries ||--o{ planned_entry_statuses : "monthly status"
    savings_goals ||--o{ planned_entries : "funding source"
```

## Table Overview

### Authentication & Authorization

| Table | Purpose | Key Fields |
|-------|---------|------------|
| users | Authenticated users | email (unique), name, password_hash |
| organizations | Multi-tenant containers | name |
| user_organizations | User-org membership with role | user_id, organization_id, user_role |
| roles | Role definitions | role_name (PK) |
| permissions | Permission definitions | permission (PK) |
| role_permissions | Role-permission mapping | role_name, permission |
| api_tokens | Agent tokens bound to one organization | token_hash (unique), scopes, last_used_at, revoked_at |

### Invitations

| Table | Purpose | Key Fields |
|-------|---------|------------|
| organization_invites | Pending org member invites | email, organization_id, expires_at |
| system_invites | System-wide admin invites | email, expires_at |

### Accounts & Transactions

| Table | Purpose | Key Fields |
|-------|---------|------------|
| accounts | Bank accounts | name, account_type, balance, organization_id |
| transactions | Financial transactions | description, original_description, amount, transaction_date, category_id, savings_goal_id, ofx_fitid, is_classified, is_ignored |

### Categories

| Table | Purpose | Key Fields |
|-------|---------|------------|
| categories | Transaction classifiers | name, icon, color, category_type, is_system, user_id, is_controllable |

`is_controllable` enables budget pacing for a category. See `docs/budget-pacing.md`.

### Budgets

| Table | Purpose |
|-------|---------|
| category_budgets | Budget per category per month (controlled_amount + sum of planned entries) |
| monthly_snapshots | Historical budget records |

### Planned Entries

| Table | Purpose | Key Fields |
|-------|---------|------------|
| planned_entries | Expected expenses/income | description, amount_min, amount_max, expected_day_start, expected_day_end, is_recurrent, entry_type, category_id, savings_goal_id |
| planned_entry_statuses | Monthly tracking | planned_entry_id, month, year, status, matched_transaction_id |
| planned_entry_tags | Planned entry-tag mapping | planned_entry_id, tag_id |

### Pattern Matching

| Table | Purpose | Key Fields |
|-------|---------|------------|
| patterns | Regex-based auto-categorization | description_pattern, weekday_pattern, amount_min, amount_max, target_category_id, target_description |

### Savings & Tags

| Table | Purpose | Key Fields |
|-------|---------|------------|
| savings_goals | Long-term savings targets | name, target_amount, goal_type (reserva/investimento), status, category_id, monthly_contribution |
| tags | User-defined transaction labels | name, color, user_id, organization_id |
| transaction_tags | Transaction-tag mapping | transaction_id, tag_id |

## Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| Serial IDs (not UUIDs) | 4x smaller, faster joins, human-readable |
| Dual User/Org FK on Accounts | Enables future account sharing |
| FITID uniqueness per account | Prevents OFX import duplicates |
| is_classified flag on transactions | Faster queries than NULL category check |
| System vs user categories | user_id NULL + is_system=true for system categories |
| Dual description fields | original_description immutable for pattern matching |

## Enums

### Account Types
checking, savings, credit_card, investment

### Transaction Types
debit (money out), credit (money in)

### Category Types
expense, income

### Entry Types (Planned)
expense, income

### Goal Types (Savings)
reserva (short-term), investimento (long-term)

### Planned Entry Status
pending, matched, dismissed, missing

## Important Constraints

- Email uniqueness on users
- UNIQUE (account_id, ofx_fitid) prevents duplicate OFX imports
- Organization isolation via composite FKs (user_id, organization_id)
- Month 1-12, year >= 2000
