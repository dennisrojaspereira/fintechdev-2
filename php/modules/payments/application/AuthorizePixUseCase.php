<?php

declare(strict_types=1);

namespace App\Modules\Payments\Application;

use App\Modules\Payments\Domain\PixGateway;
use App\Modules\Payments\Domain\PixPaymentRepository;
use RuntimeException;

final class AuthorizePixUseCase
{
    public function __construct(private PixPaymentRepository $repository, private PixGateway $gateway)
    {
    }

    public function execute(int $id)
    {
        $payment = $this->repository->findById($id);
        if (!$payment) {
            throw new RuntimeException('payment not found');
        }
        $payment->authorize();
        $saved = $this->repository->save($payment);
        $this->gateway->notifyAuthorization($saved);
        return $saved;
    }
}
