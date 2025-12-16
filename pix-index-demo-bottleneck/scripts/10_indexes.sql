-- Muitos índices (alguns redundantes de propósito) para evidenciar custo de escrita e manutenção.

create index if not exists ix_pix_created_at on pix_transactions (created_at desc);
create index if not exists ix_pix_status on pix_transactions (status);
create index if not exists ix_pix_status_created_at on pix_transactions (status, created_at desc);

create index if not exists ix_pix_payer on pix_transactions (payer_cpf);
create index if not exists ix_pix_payee on pix_transactions (payee_cpf);
create index if not exists ix_pix_payer_created_at on pix_transactions (payer_cpf, created_at desc);
create index if not exists ix_pix_payee_created_at on pix_transactions (payee_cpf, created_at desc);

create index if not exists ix_pix_bank_code on pix_transactions (bank_code);
create index if not exists ix_pix_key_type on pix_transactions (key_type);
create index if not exists ix_pix_key_value on pix_transactions (key_value);

create index if not exists ix_pix_external_ref on pix_transactions (external_ref);

create index if not exists ix_pix_pending_partial
  on pix_transactions (created_at desc)
  where status = 'PENDING';

create index if not exists ix_pix_tags_gin on pix_transactions using gin (tags);

-- redundâncias ruins (para a demo):
create index if not exists ix_pix_payer_dup on pix_transactions (payer_cpf);
create index if not exists ix_pix_created_at_dup on pix_transactions (created_at);
