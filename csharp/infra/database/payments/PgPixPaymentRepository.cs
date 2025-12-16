using FintechCsharp.Domains.Payments;
using Npgsql;

namespace FintechCsharp.Infra.Database.Payments;

public class PgPixPaymentRepository : IPixPaymentRepository
{
    private readonly NpgsqlDataSource _dataSource;

    public PgPixPaymentRepository(NpgsqlDataSource dataSource)
    {
        _dataSource = dataSource;
    }

    public async Task<PixPayment> SaveAsync(PixPayment payment, CancellationToken ct = default)
    {
        await using var conn = await _dataSource.OpenConnectionAsync(ct);
        if (payment.Id is null)
        {
            await using var cmd = new NpgsqlCommand("INSERT INTO pix_payments(amount, status) VALUES (@a, @s) RETURNING id, created_at", conn);
            cmd.Parameters.AddWithValue("a", payment.Amount);
            cmd.Parameters.AddWithValue("s", payment.Status.ToString().ToUpperInvariant());
            await using var reader = await cmd.ExecuteReaderAsync(ct);
            await reader.ReadAsync(ct);
            var id = reader.GetInt64(0);
            var createdAt = reader.IsDBNull(1) ? null : reader.GetFieldValue<DateTimeOffset?>(1);
            return PixPayment.FromPersistence(id, payment.Amount, payment.Status, createdAt);
        }

        await using var updateCmd = new NpgsqlCommand("UPDATE pix_payments SET status=@s WHERE id=@id", conn);
        updateCmd.Parameters.AddWithValue("s", payment.Status.ToString().ToUpperInvariant());
        updateCmd.Parameters.AddWithValue("id", payment.Id.Value);
        var rows = await updateCmd.ExecuteNonQueryAsync(ct);
        if (rows == 0) throw new InvalidOperationException("payment not found");

        return (await FindByIdAsync(payment.Id.Value, ct))!;
    }

    public async Task<PixPayment?> FindByIdAsync(long id, CancellationToken ct = default)
    {
        await using var conn = await _dataSource.OpenConnectionAsync(ct);
        await using var cmd = new NpgsqlCommand("SELECT id, amount, status, created_at FROM pix_payments WHERE id=@id", conn);
        cmd.Parameters.AddWithValue("id", id);
        await using var reader = await cmd.ExecuteReaderAsync(ct);
        if (!await reader.ReadAsync(ct)) return null;

        var paymentId = reader.GetInt64(0);
        var amount = reader.GetDecimal(1);
        var statusString = reader.GetString(2);
        var status = Enum.TryParse<PaymentStatus>(statusString, true, out var parsed) ? parsed : PaymentStatus.Created;
        var createdAt = reader.IsDBNull(3) ? null : reader.GetFieldValue<DateTimeOffset?>(3);
        return PixPayment.FromPersistence(paymentId, amount, status, createdAt);
    }
}
