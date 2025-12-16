using FintechCsharp.Domains.Payments;

namespace FintechCsharp.Infra.Messaging.Pix;

public class BacenPixGateway : IPixGateway
{
    private readonly ILogger<BacenPixGateway> _logger;

    public BacenPixGateway(ILogger<BacenPixGateway> logger)
    {
        _logger = logger;
    }

    public void NotifyCreation(PixPayment payment) =>
        _logger.LogInformation("[bacen] created pix payment id={Id} amount={Amount}", payment.Id, payment.Amount);

    public void NotifyAuthorization(PixPayment payment) =>
        _logger.LogInformation("[bacen] authorized pix payment id={Id}", payment.Id);

    public void NotifySettlement(PixPayment payment) =>
        _logger.LogInformation("[bacen] settled pix payment id={Id}", payment.Id);
}
