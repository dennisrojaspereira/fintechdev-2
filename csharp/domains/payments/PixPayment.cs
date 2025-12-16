namespace FintechCsharp.Domains.Payments;

public class PixPayment
{
    public long? Id { get; private set; }
    public decimal Amount { get; private set; }
    public PaymentStatus Status { get; private set; }
    public DateTimeOffset? CreatedAt { get; private set; }

    private PixPayment(long? id, decimal amount, PaymentStatus status, DateTimeOffset? createdAt)
    {
        if (amount <= 0) throw new ArgumentException("amount must be > 0", nameof(amount));
        Id = id;
        Amount = amount;
        Status = status;
        CreatedAt = createdAt;
    }

    public static PixPayment Create(decimal amount) => new(null, amount, PaymentStatus.Created, null);

    public static PixPayment FromPersistence(long id, decimal amount, PaymentStatus status, DateTimeOffset? createdAt)
        => new(id, amount, status, createdAt);

    public void Authorize()
    {
        if (Status != PaymentStatus.Created) throw new InvalidOperationException("Only CREATED payments can be authorized");
        Status = PaymentStatus.Authorized;
    }

    public void Settle()
    {
        if (Status != PaymentStatus.Authorized) throw new InvalidOperationException("Only AUTHORIZED payments can be settled");
        Status = PaymentStatus.Settled;
    }
}
