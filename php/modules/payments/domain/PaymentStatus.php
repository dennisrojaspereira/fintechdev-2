<?php

declare(strict_types=1);

namespace App\Modules\Payments\Domain;

final class PaymentStatus
{
    public const CREATED = 'CREATED';
    public const AUTHORIZED = 'AUTHORIZED';
    public const SETTLED = 'SETTLED';

    public static function all(): array
    {
        return [self::CREATED, self::AUTHORIZED, self::SETTLED];
    }
}
