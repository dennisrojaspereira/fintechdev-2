<?php

declare(strict_types=1);

namespace App\Modules\Payments\Infra\Persistence;

use App\Modules\Payments\Domain\PaymentStatus;
use App\Modules\Payments\Domain\PixPayment;
use App\Modules\Payments\Domain\PixPaymentRepository;
use PDO;

final class PdoPixPaymentRepository implements PixPaymentRepository
{
    public function __construct(private PDO $pdo)
    {
    }

    public function save(PixPayment $payment): PixPayment
    {
        if ($payment->id === null) {
            $stmt = $this->pdo->prepare('INSERT INTO pix_payments(amount, status) VALUES (:amount, :status) RETURNING id, created_at');
            $stmt->execute(['amount' => $payment->amount, 'status' => $payment->status]);
            $row = $stmt->fetch(PDO::FETCH_ASSOC);
            return PixPayment::fromRow($row);
        }

        $stmt = $this->pdo->prepare('UPDATE pix_payments SET status = :status WHERE id = :id');
        $stmt->execute(['status' => $payment->status, 'id' => $payment->id]);
        $found = $this->findById($payment->id);
        if (!$found) {
            throw new RuntimeException('payment not found');
        }
        return $found;
    }

    public function findById(int $id): ?PixPayment
    {
        $stmt = $this->pdo->prepare('SELECT id, amount, status, created_at FROM pix_payments WHERE id = :id');
        $stmt->execute(['id' => $id]);
        $row = $stmt->fetch(PDO::FETCH_ASSOC);
        if (!$row) {
            return null;
        }
        $status = in_array($row['status'], PaymentStatus::all(), true) ? $row['status'] : PaymentStatus::CREATED;
        $row['status'] = $status;
        return PixPayment::fromRow($row);
    }
}
