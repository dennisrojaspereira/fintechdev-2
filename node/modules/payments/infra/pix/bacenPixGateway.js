export class BacenPixGateway {
  notifyCreation(payment) {
    console.log(`[bacen] created pix payment id=${payment.id} amount=${payment.amount}`);
  }
  notifyAuthorization(payment) {
    console.log(`[bacen] authorized pix payment id=${payment.id}`);
  }
  notifySettlement(payment) {
    console.log(`[bacen] settled pix payment id=${payment.id}`);
  }
}
