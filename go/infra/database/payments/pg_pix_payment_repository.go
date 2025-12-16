package paymentsdb

import (
	"context"
	"errors"
	"fintech-go/domains/payments"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgPixPaymentRepository struct {
	pool *pgxpool.Pool
}

func NewPgPixPaymentRepository(pool *pgxpool.Pool) *PgPixPaymentRepository {
	return &PgPixPaymentRepository{pool: pool}
}

func (r *PgPixPaymentRepository) Save(payment *payments.PixPayment) (*payments.PixPayment, error) {
	if payment.ID == 0 {
		row := r.pool.QueryRow(context.Background(),
			"INSERT INTO pix_payments(amount, status) VALUES ($1, $2) RETURNING id, created_at",
			payment.Amount, payment.Status,
		)
		if err := row.Scan(&payment.ID, &payment.CreatedAt); err != nil {
			return nil, err
		}
		return payment, nil
	}

	cmdTag, err := r.pool.Exec(context.Background(), "UPDATE pix_payments SET status=$1 WHERE id=$2", payment.Status, payment.ID)
	if err != nil {
		return nil, err
	}
	if cmdTag.RowsAffected() == 0 {
		return nil, errors.New("payment not found")
	}
	updated, err := r.FindByID(payment.ID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *PgPixPaymentRepository) FindByID(id int64) (*payments.PixPayment, error) {
	row := r.pool.QueryRow(context.Background(), "SELECT id, amount, status, created_at FROM pix_payments WHERE id=$1", id)
	p := payments.PixPayment{}
	if err := row.Scan(&p.ID, &p.Amount, &p.Status, &p.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}
