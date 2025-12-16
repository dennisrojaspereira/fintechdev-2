# Pix Index Demo (Postgres + Docker Compose)

Laboratório para demonstrar **quando o Postgres vira gargalo** ao manter uma tabela “tipo Pix”
com **muitos índices (inclusive redundantes de propósito)**.

O loader:
1) cria a tabela
2) insere N registros via `COPY`
3) cria índices (antes ou depois do load)
4) roda `ANALYZE`

## Rodar
```bash
docker compose up --build
```

## Ajustar volume de dados
Exemplos:
```bash
ROWS=200000 docker compose up --build
ROWS=1000000 docker compose up --build
```

## Comparar modos (impacto dos índices na escrita)
- `INDEX_MODE=after` (default): carrega primeiro, cria índices depois
- `INDEX_MODE=before`: cria índices antes (inserção tende a ficar bem mais lenta)

```bash
ROWS=500000 INDEX_MODE=after  docker compose up --build
ROWS=500000 INDEX_MODE=before docker compose up --build
```

## Entrar no banco
```bash
docker exec -it pix-postgres psql -U pix -d pixdemo
```

## Consultas para a demo
### Tamanho da tabela e dos índices
```sql
\dt+
\i /scripts/20_inspect.sql
```

### Query típica (últimos Pix de um pagador)
```sql
explain (analyze, buffers)
select *
from pix_transactions
where payer_cpf = '00000000000'
order by created_at desc
limit 50;
```

No `EXPLAIN`, compare:
- `shared hit` (cache) vs `shared read` (I/O em disco)
- tempo total vs tempo em leitura/execução

### Locks (se você rodar carga concorrente)
```sql
select locktype, relation::regclass, mode, granted
from pg_locks
where relation is not null
order by granted, relation;
```

## Por que isso mostra “não consigo mais escalar”?
- Cada índice é uma estrutura extra para atualizar em **toda escrita**
- Índices redundantes aumentam **CPU** (manutenção) e **I/O** (páginas no disco)
- GIN em JSONB é ótimo para busca, mas pode ser **caro** para escrita
