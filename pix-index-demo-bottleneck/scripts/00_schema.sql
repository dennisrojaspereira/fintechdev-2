create extension if not exists pgcrypto;

drop table if exists pix_transactions;

create table pix_transactions (
  id uuid primary key default gen_random_uuid(),
  end_to_end_id text not null,
  correlation_id text not null,
  external_ref text null,

  payer_cpf char(11) not null,
  payee_cpf char(11) not null,

  bank_code char(3) not null,
  key_type text not null,     -- CPF, EMAIL, PHONE, EVP
  key_value text not null,

  amount_cents bigint not null,
  status text not null,       -- CREATED, PENDING, SETTLED, FAILED, CANCELED
  created_at timestamptz not null,
  updated_at timestamptz not null,

  tags jsonb not null default '{}'::jsonb
);

alter table pix_transactions add constraint uq_end_to_end_id unique (end_to_end_id);
alter table pix_transactions add constraint uq_correlation_id unique (correlation_id);
