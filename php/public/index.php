<?php
declare(strict_types=1);

use Psr\Http\Message\ResponseInterface as Response;
use Psr\Http\Message\ServerRequestInterface as Request;
use Slim\Factory\AppFactory;
use App\Modules\Payments\Api\PaymentsFacade;
use App\Modules\Payments\Application\AuthorizePixUseCase;
use App\Modules\Payments\Application\CreatePixPaymentUseCase;
use App\Modules\Payments\Application\SettlePixUseCase;
use App\Modules\Payments\Infra\Persistence\PdoPixPaymentRepository;
use App\Modules\Payments\Infra\Pix\BacenPixGateway;
use Monolog\Handler\StreamHandler;
use Monolog\Logger;

require __DIR__ . '/../vendor/autoload.php';

$dsn = getenv('DATABASE_URL');
if (!$dsn) {
  fwrite(STDERR, "DATABASE_URL is required\n");
  exit(1);
}

function pdo_from_dsn(string $dsn): PDO {
  // expected: postgres://user:pass@host:port/dbname
  $parts = parse_url($dsn);
  $host = $parts['host'] ?? 'localhost';
  $port = $parts['port'] ?? 5432;
  $user = $parts['user'] ?? 'fintech';
  $pass = $parts['pass'] ?? 'fintech';
  $db   = ltrim($parts['path'] ?? '/fintech', '/');
  $pdoDsn = "pgsql:host={$host};port={$port};dbname={$db}";
  $pdo = new PDO($pdoDsn, $user, $pass, [PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION]);
  return $pdo;
}

($pdo = pdo_from_dsn($dsn)) or exit(1);

$logger = new Logger('payments');
$logger->pushHandler(new StreamHandler('php://stdout', Logger::INFO));

$repository = new PdoPixPaymentRepository($pdo);
$gateway = new BacenPixGateway($logger);
$facade = new PaymentsFacade(
    new CreatePixPaymentUseCase($repository, $gateway),
    new AuthorizePixUseCase($repository, $gateway),
    new SettlePixUseCase($repository, $gateway),
    $repository
);

$app = AppFactory::create();
$app->addBodyParsingMiddleware();

$facade->register(
    fn(string $path, callable $handler) => $app->get($path, $handler),
    fn(string $path, callable $handler) => $app->post($path, $handler)
);

$port = getenv('PORT') ?: '8080';
$server = sprintf('0.0.0.0:%s', $port);
fwrite(STDOUT, "php-service listening on :{$port}\n");
$app->run();
