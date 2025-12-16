using FintechCsharp.Domains.Payments;

namespace FintechCsharp.Domains.Payments.Application;

public class AuthorizePixUseCase
{
    private readonly IPixPaymentRepository _repository;
    private readonly IPixGateway _gateway;

    public AuthorizePixUseCase(IPixPaymentRepository repository, IPixGateway gateway)
    {
        _repository = repository;
        _gateway = gateway;
    }

    public async Task<PixPayment> ExecuteAsync(long id, CancellationToken ct = default)
    {
        var payment = await _repository.FindByIdAsync(id, ct) ?? throw new InvalidOperationException("payment not found");
        payment.Authorize();
        var saved = await _repository.SaveAsync(payment, ct);
        _gateway.NotifyAuthorization(saved);
        return saved;
    }
}
