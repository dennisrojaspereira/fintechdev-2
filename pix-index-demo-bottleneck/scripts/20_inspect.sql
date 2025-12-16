select
  relname as table_name,
  pg_size_pretty(pg_total_relation_size(relid)) as total_size,
  pg_size_pretty(pg_relation_size(relid)) as table_size
from pg_catalog.pg_statio_user_tables
where relname = 'pix_transactions';

select
  indexrelname as index_name,
  pg_size_pretty(pg_relation_size(indexrelid)) as index_size,
  idx_scan
from pg_stat_user_indexes
where relname = 'pix_transactions'
order by pg_relation_size(indexrelid) desc;
