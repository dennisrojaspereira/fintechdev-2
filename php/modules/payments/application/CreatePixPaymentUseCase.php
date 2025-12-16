<?php

declare(strict_types=1);

namespace App\Modules\Payments\Application;

use App\Modules\Payments\Domain\PixGateway;
use App\Modules\Payments\Domain\PixPayment;
use App\Modules\Payments\Domain\PixPaymentRepository;

final class CreatePixPaymentUseCase
{
    public function __construct(private PixPaymentRepository $repository, private PixGateway $gateway)
    {
    }

    public function execute(float $amount): PixPayment
    {
        $payment = PixPayment::create($amount);
        $saved = $this->repository->save($payment);
        $this->gateway->notifyCreation($saved);
        return $saved;
    }
}
