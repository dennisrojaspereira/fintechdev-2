<?php

declare(strict_types=1);

namespace App\Modules\Payments\Infra\Pix;

use App\Modules\Payments\Domain\PixGateway;
use App\Modules\Payments\Domain\PixPayment;
use Psr\Log\LoggerInterface;

final class BacenPixGateway implements PixGateway
{
    public function __construct(private LoggerInterface $logger)
    {
    }

    public function notifyCreation(PixPayment $payment): void
    {
        $this->logger->info('[bacen] created pix payment', ['id' => $payment->id, 'amount' => $payment->amount]);
    }

    public function notifyAuthorization(PixPayment $payment): void
    {
        $this->logger->info('[bacen] authorized pix payment', ['id' => $payment->id]);
    }

    public function notifySettlement(PixPayment $payment): void
    {
        $this->logger->info('[bacen] settled pix payment', ['id' => $payment->id]);
    }
}
