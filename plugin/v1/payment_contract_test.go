package pluginv1

import "testing"

func TestPaymentReconciliationWireContract(t *testing.T) {
	methods := File_plugin_v1_payment_proto.Services().ByName("PaymentService").Methods()
	if methods.ByName("ClosePayment") == nil {
		t.Fatal("no close operation")
	}
	r := (&RefundRpcRequest{}).ProtoReflect().Descriptor().Fields()
	if r.ByNumber(6) == nil || r.ByNumber(6).Name() != "order_no" || r.ByNumber(7) == nil || r.ByNumber(7).Name() != "total_amount" {
		t.Fatal("must include original payment reference and total")
	}
	cap := (&PaymentCapability{}).ProtoReflect().Descriptor().Fields()
	if cap.ByName("query") == nil || cap.ByName("close") == nil || cap.ByName("refund") == nil {
		t.Fatal("no capabilities")
	}
}
