package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-travel/internal/middleware"
	"go-travel/internal/model"
	"go-travel/internal/service"
)

// FeaturesHandler exposes the additive user features: favorites, price alerts
// and the ticket price calendar. Existing endpoints and their contracts are
// not touched.
type FeaturesHandler struct {
	svc *service.FeaturesService
}

func NewFeaturesHandler(svc *service.FeaturesService) *FeaturesHandler {
	return &FeaturesHandler{svc: svc}
}

func (h *FeaturesHandler) RegisterRoutes(r *gin.RouterGroup, mw *middleware.AuthMiddleware) {
	// Public price calendar. Registered before /tickets/:id (in TicketHandler)
	// so the static segment always wins over the parameter route.
	r.GET("/tickets/calendar", h.ticketCalendar)

	favorites := r.Group("/favorites", mw.Required())
	{
		favorites.GET("", h.listFavorites)
		favorites.POST("", h.addFavorite)
		favorites.DELETE("/:id", h.deleteFavorite)
		favorites.DELETE("/entity/:entity_type/:entity_id", h.deleteFavoriteByEntity)
	}

	alerts := r.Group("/price-alerts", mw.Required())
	{
		alerts.GET("", h.listPriceAlerts)
		alerts.POST("", h.createPriceAlert)
		alerts.GET("/:id", h.getPriceAlert)
		alerts.PATCH("/:id", h.updatePriceAlert)
		alerts.DELETE("/:id", h.deletePriceAlert)
		alerts.POST("/:id/check", h.checkPriceAlert)
	}

	admin := r.Group("/admin", mw.RequireRoles("admin"))
	{
		admin.POST("/price-alerts/check", h.runPriceAlerts)
	}
}

func (h *FeaturesHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrFeatureValidation):
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
	case errors.Is(err, service.ErrFeatureNotFound):
		c.JSON(http.StatusNotFound, model.Response{Success: false, Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, model.Response{Success: false, Error: err.Error()})
	}
}

// --- Favorites --------------------------------------------------------------

type addFavoriteRequest struct {
	EntityType string `json:"entity_type" binding:"required"`
	EntityID   string `json:"entity_id" binding:"required"`
}

func (h *FeaturesHandler) addFavorite(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	var req addFavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	entityID, err := uuid.Parse(req.EntityID)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid entity_id"})
		return
	}
	f, created, err := h.svc.AddFavorite(c.Request.Context(), userID, req.EntityType, entityID)
	if err != nil {
		h.fail(c, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, model.Response{Success: true, Data: f})
}

func (h *FeaturesHandler) listFavorites(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	items, err := h.svc.ListFavorites(c.Request.Context(), userID, c.Query("entity_type"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    items,
		Meta:    gin.H{"total": len(items)},
	})
}

func (h *FeaturesHandler) deleteFavorite(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	if err := h.svc.DeleteFavorite(c.Request.Context(), userID, id); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: gin.H{"deleted": true, "id": id}})
}

func (h *FeaturesHandler) deleteFavoriteByEntity(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	entityID, err := uuid.Parse(c.Param("entity_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid entity_id"})
		return
	}
	entityType := c.Param("entity_type")
	if err := h.svc.DeleteFavoriteByEntity(c.Request.Context(), userID, entityType, entityID); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: gin.H{
		"deleted": true, "entity_type": entityType, "entity_id": entityID,
	}})
}

// --- Price alerts -----------------------------------------------------------

func (h *FeaturesHandler) createPriceAlert(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	var req model.PriceAlert
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	a, err := h.svc.CreatePriceAlert(c.Request.Context(), userID, &req)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, model.Response{Success: true, Data: a})
}

func (h *FeaturesHandler) listPriceAlerts(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	items, err := h.svc.ListPriceAlerts(c.Request.Context(), userID, c.Query("kind"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    items,
		Meta:    gin.H{"total": len(items)},
	})
}

func (h *FeaturesHandler) getPriceAlert(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	a, err := h.svc.GetPriceAlert(c.Request.Context(), userID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: a})
}

type updatePriceAlertRequest struct {
	Active      *bool    `json:"active"`
	TargetPrice *float64 `json:"target_price"`
	Currency    *string  `json:"currency"`
}

func (h *FeaturesHandler) updatePriceAlert(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	var req updatePriceAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	a, err := h.svc.UpdatePriceAlert(c.Request.Context(), userID, id, req.Active, req.TargetPrice, req.Currency)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: a})
}

func (h *FeaturesHandler) deletePriceAlert(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	if err := h.svc.DeletePriceAlert(c.Request.Context(), userID, id); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: gin.H{"deleted": true, "id": id}})
}

func (h *FeaturesHandler) checkPriceAlert(c *gin.Context) {
	userID, err := uuid.Parse(userIDFromContext(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.Response{Success: false, Error: "authorization required"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	res, err := h.svc.CheckPriceAlert(c.Request.Context(), userID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: res})
}

func (h *FeaturesHandler) runPriceAlerts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	run := h.svc.EvaluateAllPriceAlerts(ctx)
	c.JSON(http.StatusOK, model.Response{Success: true, Data: run})
}

// --- Price calendar ---------------------------------------------------------

func (h *FeaturesHandler) ticketCalendar(c *gin.Context) {
	filter, _, err := parseTicketFilterWithFrom(c, false)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	cal, err := h.svc.TicketCalendar(c.Request.Context(), filter, c.Query("month"), c.Query("from"), c.Query("to"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: cal})
}
