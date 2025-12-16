using FintechCsharp.Domains.Payments;
using FintechCsharp.Domains.Payments.Application;

namespace FintechCsharp.Apps.PaymentsApi.Api;

public static class PaymentsEndpoints
{
    public static IEndpointRouteBuilder MapPaymentsEndpoints(this IEndpointRouteBuilder app)
    {
        var group = app.MapGroup("/payments");

        group.MapGet("/health", () => Results.Json(new { status = "ok" }));

        group.MapPost("/pix", async (CreatePixPaymentRequest req, CreatePixPaymentUseCase uc, CancellationToken ct) =>
        {
            if (req is null || req.Amount <= 0) return Results.BadRequest("amount must be > 0");
            try
            {
                var payment = await uc.ExecuteAsync(req.Amount, ct);
                return Results.Json(ToResponse(payment));
            }
            catch (Exception ex)
            {
                return Results.BadRequest(ex.Message);
            }
        });

        group.MapPost("/pix/{id:long}/authorize", async (long id, AuthorizePixUseCase uc, CancellationToken ct) =>
        {
            try
            {
                var payment = await uc.ExecuteAsync(id, ct);
                return Results.Json(ToResponse(payment));
            }
            catch (InvalidOperationException ex)
            {
                return Results.NotFound(ex.Message);
            }
            catch (Exception ex)
            {
                return Results.BadRequest(ex.Message);
            }
        });

        group.MapPost("/pix/{id:long}/settle", async (long id, SettlePixUseCase uc, CancellationToken ct) =>
        {
            try
            {
                var payment = await uc.ExecuteAsync(id, ct);
                return Results.Json(ToResponse(payment));
            }
            catch (InvalidOperationException ex)
            {
                return Results.NotFound(ex.Message);
            }
            catch (Exception ex)
            {
                return Results.BadRequest(ex.Message);
            }
        });

        group.MapGet("/pix/{id:long}", async (long id, IPixPaymentRepository repo, CancellationToken ct) =>
        {
            var payment = await repo.FindByIdAsync(id, ct);
            return payment is null ? Results.NotFound("payment not found") : Results.Json(ToResponse(payment));
        });

        return app;
    }

    private static object ToResponse(PixPayment payment) => new
    {
        id = payment.Id,
        amount = payment.Amount,
        status = payment.Status.ToString().ToUpperInvariant(),
        createdAt = payment.CreatedAt
    };
}

public record CreatePixPaymentRequest(decimal Amount);
