<?php

declare(strict_types=1);

namespace App\Modules\Payments\Domain;

interface PixGateway
{
    public function notifyCreation(PixPayment $payment): void;
    public function notifyAuthorization(PixPayment $payment): void;
    public function notifySettlement(PixPayment $payment): void;
}
