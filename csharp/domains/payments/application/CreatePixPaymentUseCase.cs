using FintechCsharp.Domains.Payments;

namespace FintechCsharp.Domains.Payments.Application;

public class CreatePixPaymentUseCase
{
    private readonly IPixPaymentRepository _repository;
    private readonly IPixGateway _gateway;

    public CreatePixPaymentUseCase(IPixPaymentRepository repository, IPixGateway gateway)
    {
        _repository = repository;
        _gateway = gateway;
    }

    public async Task<PixPayment> ExecuteAsync(decimal amount, CancellationToken ct = default)
    {
        var payment = PixPayment.Create(amount);
        var saved = await _repository.SaveAsync(payment, ct);
        _gateway.NotifyCreation(saved);
        return saved;
    }
}
