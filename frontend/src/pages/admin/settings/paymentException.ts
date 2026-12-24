import type { PaymentException } from "../../../services/types";

/** Check server eligibility again at submit time, without normalizing the confirmation. */
export function refundAllowed(receipt: PaymentException, confirmation: string) {
  return receipt.can_refund === true && receipt.status === "manual" &&
    ["late_payment", "duplicate_payment"].includes(receipt.reason) &&
    Number.isSafeInteger(receipt.amount_cents) && receipt.amount_cents > 0 &&
    !!receipt.trade_no?.trim() && receipt.trade_no === confirmation;
}
