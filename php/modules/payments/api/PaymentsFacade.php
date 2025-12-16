<?php

declare(strict_types=1);

namespace App\Modules\Payments\Api;

use App\Modules\Payments\Application\AuthorizePixUseCase;
use App\Modules\Payments\Application\CreatePixPaymentUseCase;
use App\Modules\Payments\Application\SettlePixUseCase;
use App\Modules\Payments\Domain\PixPaymentRepository;
use Psr\Http\Message\ResponseInterface as Response;
use Psr\Http\Message\ServerRequestInterface as Request;

final class PaymentsFacade
{
    public function __construct(
        private CreatePixPaymentUseCase $createUseCase,
        private AuthorizePixUseCase $authorizeUseCase,
        private SettlePixUseCase $settleUseCase,
        private PixPaymentRepository $repository
    ) {
    }

    public function register(
        callable $get,
        callable $post
    ): void {
        $get('/payments/health', function (Request $request, Response $response) {
            $payload = json_encode(['status' => 'ok']);
            $response->getBody()->write($payload);
            return $response->withHeader('Content-Type', 'application/json');
        });

        $post('/payments/pix', function (Request $request, Response $response) {
            $body = $request->getParsedBody();
            $amount = isset($body['amount']) ? (float)$body['amount'] : 0.0;
            if ($amount <= 0) {
                $response->getBody()->write('amount must be > 0');
                return $response->withStatus(400);
            }
            $payment = $this->createUseCase->execute($amount);
            $response->getBody()->write(json_encode($payment));
            return $response->withHeader('Content-Type', 'application/json');
        });

        $post('/payments/pix/{id}/authorize', function (Request $request, Response $response, array $args) {
            $id = (int)$args['id'];
            try {
                $payment = $this->authorizeUseCase->execute($id);
                $response->getBody()->write(json_encode($payment));
                return $response->withHeader('Content-Type', 'application/json');
            } catch (\RuntimeException $e) {
                $response->getBody()->write($e->getMessage());
                return $response->withStatus(404);
            } catch (\Throwable $e) {
                $response->getBody()->write($e->getMessage());
                return $response->withStatus(400);
            }
        });

        $post('/payments/pix/{id}/settle', function (Request $request, Response $response, array $args) {
            $id = (int)$args['id'];
            try {
                $payment = $this->settleUseCase->execute($id);
                $response->getBody()->write(json_encode($payment));
                return $response->withHeader('Content-Type', 'application/json');
            } catch (\RuntimeException $e) {
                $response->getBody()->write($e->getMessage());
                return $response->withStatus(404);
            } catch (\Throwable $e) {
                $response->getBody()->write($e->getMessage());
                return $response->withStatus(400);
            }
        });

        $get('/payments/pix/{id}', function (Request $request, Response $response, array $args) {
            $id = (int)$args['id'];
            $payment = $this->repository->findById($id);
            if (!$payment) {
                $response->getBody()->write('payment not found');
                return $response->withStatus(404);
            }
            $response->getBody()->write(json_encode($payment));
            return $response->withHeader('Content-Type', 'application/json');
        });
    }
}
