import os
import time
import csv
import json
import random
import string
import datetime
from pathlib import Path

import psycopg

PGHOST = os.getenv("PGHOST", "localhost")
PGPORT = int(os.getenv("PGPORT", "5432"))
PGDATABASE = os.getenv("PGDATABASE", "pixdemo")
PGUSER = os.getenv("PGUSER", "pix")
PGPASSWORD = os.getenv("PGPASSWORD", "pix")

ROWS = int(os.getenv("ROWS", "500000"))
CHUNK = int(os.getenv("CHUNK", "50000"))
INDEX_MODE = os.getenv("INDEX_MODE", "after").lower()

OUT_DIR = Path("/out")
OUT_DIR.mkdir(parents=True, exist_ok=True)

def cpf_for_demo(i: int) -> str:
    # fixa alguns cpfs para consultas previsíveis
    if i % 1000 == 0:
        return "00000000000"
    if i % 777 == 0:
        return "11111111111"
    return f"{random.randint(0, 99999999999):011d}"

def make_row(i: int, base_ts: datetime.datetime):
    created = base_ts - datetime.timedelta(seconds=random.randint(0, 60*60*24*30))
    updated = created + datetime.timedelta(seconds=random.randint(0, 60*60))
    status = random.choices(
        ["CREATED","PENDING","SETTLED","FAILED","CANCELED"],
        weights=[5, 20, 65, 7, 3],
        k=1
    )[0]
    bank_code = random.choice(["001","033","104","237","341","260","290"])
    key_type = random.choice(["CPF","EMAIL","PHONE","EVP"])
    payer = cpf_for_demo(i)
    payee = cpf_for_demo(i + 999)
    amount = random.randint(1, 500000)

    end_to_end_id = f"E{random.randint(10**25, 10**26-1)}"
    correlation_id = f"corr-{random.randint(10**12, 10**13-1)}-{i}"
    external_ref = None if i % 5 else f"ext-{i}"

    if key_type == "CPF":
        key_value = payer
    elif key_type == "EMAIL":
        key_value = f"user{i}@example.com"
    elif key_type == "PHONE":
        key_value = f"+55119{random.randint(10**7, 10**8-1)}"
    else:
        key_value = f"evp-{random.randint(10**12, 10**13-1)}"

    tags = {
        "channel": random.choice(["APP","WEB","API"]),
        "risk": random.choice(["LOW","MEDIUM","HIGH"]),
        "merchant": f"m{random.randint(1, 5000)}"
    }

    return [
        end_to_end_id,
        correlation_id,
        external_ref,
        payer,
        payee,
        bank_code,
        key_type,
        key_value,
        amount,
        status,
        created.isoformat(),
        updated.isoformat(),
        json.dumps(tags),
    ]

def run_sql(conn, path: str):
    sql = Path(path).read_text(encoding="utf-8")
    with conn.cursor() as cur:
        cur.execute(sql)
    conn.commit()

def copy_csv(conn, csv_path: Path):
    with conn.cursor() as cur, csv_path.open("r", encoding="utf-8") as f:
        cur.copy(
            '''
            COPY pix_transactions (
              end_to_end_id, correlation_id, external_ref,
              payer_cpf, payee_cpf,
              bank_code, key_type, key_value,
              amount_cents, status,
              created_at, updated_at,
              tags
            )
            FROM STDIN WITH (FORMAT csv, HEADER true)
            ''',
            f
        )
    conn.commit()

if __name__ == "__main__":
    dsn = f"host={PGHOST} port={PGPORT} dbname={PGDATABASE} user={PGUSER} password={PGPASSWORD}"
    print(f"[loader] Connecting to Postgres: {PGHOST}:{PGPORT}/{PGDATABASE} as {PGUSER}")

    t0 = time.time()
    with psycopg.connect(dsn, autocommit=False) as conn:
        conn.execute("select 1")

        print("[loader] Creating schema...")
        run_sql(conn, "/scripts/00_schema.sql")

        if INDEX_MODE == "before":
            print("[loader] Creating indexes BEFORE load (mais pesado para escrita)...")
            run_sql(conn, "/scripts/10_indexes.sql")

        base_ts = datetime.datetime.now(datetime.timezone.utc)

        remaining = ROWS
        batch = 0
        while remaining > 0:
            n = min(CHUNK, remaining)
            batch += 1
            csv_path = OUT_DIR / f"pix_{batch:04d}.csv"

            print(f"[loader] Generating CSV batch {batch} with {n} rows -> {csv_path}")
            with csv_path.open("w", newline="", encoding="utf-8") as f:
                w = csv.writer(f)
                w.writerow([
                    "end_to_end_id","correlation_id","external_ref",
                    "payer_cpf","payee_cpf",
                    "bank_code","key_type","key_value",
                    "amount_cents","status",
                    "created_at","updated_at",
                    "tags"
                ])
                for i in range(n):
                    w.writerow(make_row((batch-1)*CHUNK + i, base_ts))

            print(f"[loader] COPY into Postgres batch {batch}...")
            t_batch = time.time()
            copy_csv(conn, csv_path)
            print(f"[loader] Batch {batch} loaded in {time.time()-t_batch:.2f}s")
            remaining -= n

        if INDEX_MODE == "after":
            print("[loader] Creating indexes AFTER load (construção pode demorar)...")
            run_sql(conn, "/scripts/10_indexes.sql")

        with conn.cursor() as cur:
            cur.execute("analyze pix_transactions;")
        conn.commit()

    print(f"[loader] Done. Total time: {time.time()-t0:.2f}s")
