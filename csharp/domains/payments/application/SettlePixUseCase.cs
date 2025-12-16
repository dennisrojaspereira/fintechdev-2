using FintechCsharp.Domains.Payments;

namespace FintechCsharp.Domains.Payments.Application;

public class SettlePixUseCase
{
    private readonly IPixPaymentRepository _repository;
    private readonly IPixGateway _gateway;

    public SettlePixUseCase(IPixPaymentRepository repository, IPixGateway gateway)
    {
        _repository = repository;
        _gateway = gateway;
    }

    public async Task<PixPayment> ExecuteAsync(long id, CancellationToken ct = default)
    {
        var payment = await _repository.FindByIdAsync(id, ct) ?? throw new InvalidOperationException("payment not found");
        payment.Settle();
        var saved = await _repository.SaveAsync(payment, ct);
        _gateway.NotifySettlement(saved);
        return saved;
    }
}
