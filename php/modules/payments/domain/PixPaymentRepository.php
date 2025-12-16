<?php

declare(strict_types=1);

namespace App\Modules\Payments\Domain;

interface PixPaymentRepository
{
    public function save(PixPayment $payment): PixPayment;

    public function findById(int $id): ?PixPayment;
}
