<?php

declare(strict_types=1);

namespace App\Modules\Payments\Domain;

use InvalidArgumentException;
use RuntimeException;

final class PixPayment
{
    public ?int $id;
    public float $amount;
    public string $status;
    public ?string $createdAt;

    private function __construct(?int $id, float $amount, string $status, ?string $createdAt)
    {
        if ($amount <= 0) {
            throw new InvalidArgumentException('amount must be > 0');
        }
        $this->id = $id;
        $this->amount = $amount;
        $this->status = $status;
        $this->createdAt = $createdAt;
    }

    public static function create(float $amount): self
    {
        return new self(null, $amount, PaymentStatus::CREATED, null);
    }

    public static function fromRow(array $row): self
    {
        return new self((int)$row['id'], (float)$row['amount'], (string)$row['status'], $row['created_at'] ?? null);
    }

    public function authorize(): void
    {
        if ($this->status !== PaymentStatus::CREATED) {
            throw new RuntimeException('Only CREATED payments can be authorized');
        }
        $this->status = PaymentStatus::AUTHORIZED;
    }

    public function settle(): void
    {
        if ($this->status !== PaymentStatus::AUTHORIZED) {
            throw new RuntimeException('Only AUTHORIZED payments can be settled');
        }
        $this->status = PaymentStatus::SETTLED;
    }
}
