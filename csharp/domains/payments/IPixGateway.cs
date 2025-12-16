namespace FintechCsharp.Domains.Payments;

public interface IPixGateway
{
    void NotifyCreation(PixPayment payment);
    void NotifyAuthorization(PixPayment payment);
    void NotifySettlement(PixPayment payment);
}
