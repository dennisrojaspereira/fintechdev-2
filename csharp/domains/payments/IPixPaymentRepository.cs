namespace FintechCsharp.Domains.Payments;

public interface IPixPaymentRepository
{
    Task<PixPayment> SaveAsync(PixPayment payment, CancellationToken ct = default);
    Task<PixPayment?> FindByIdAsync(long id, CancellationToken ct = default);
}
