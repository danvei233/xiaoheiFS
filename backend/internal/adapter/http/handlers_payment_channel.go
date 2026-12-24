package http

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"xiaoheiplay/internal/domain"
)

func paymentClientExtra(c *gin.Context, extra map[string]string) map[string]string {
	return map[string]string{"client_ip": c.ClientIP(), "device": detectEZPayDeviceFromUA(c.GetHeader("User-Agent")), "openid": extra["openid"]}
}
func (h *Handler) PaymentStatus(c *gin.Context) {
	var uri struct {
		Scene string `uri:"scene" binding:"required,oneof=wallet order"`
		ID    int64  `uri:"id" binding:"required,gt=0"`
	}
	if h.paymentSvc == nil || c.ShouldBindUri(&uri) != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	res, err := h.paymentSvc.CheckoutStatus(c, getUserID(c), uri.Scene, uri.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": domain.ErrNotFound.Error()})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, toPaymentSelectDTO(res))
}
func (h *Handler) AdminPaymentExceptions(c *gin.Context) {
	if h.paymentSvc == nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	limit, offset := paging(c)
	rows, err := h.paymentSvc.ListPaymentExceptions(c, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrPaymentUnconfirmed.Error()})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"items": rows})
}
func (h *Handler) AdminPaymentReverse(c *gin.Context) {
	var uri siteIDURI
	var data struct {
		Confirm string `json:"confirm_trade_no" binding:"required,max=191"`
	}
	if h.paymentSvc == nil || c.ShouldBindUri(&uri) != nil || bindJSON(c, &data) != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	if err := h.paymentSvc.RefundException(c, getUserID(c), uri.ID, data.Confirm); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": domain.ErrPaymentReview.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
