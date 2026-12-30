package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-travel/internal/model"
	"go-travel/internal/service"
)

// parseHotelFilter reads the additive hotel filters. Unknown sort values fall
// back to the default rating ordering so clients never get a hard failure for
// an optional parameter.
func parseHotelFilter(c *gin.Context) model.HotelFilter {
	f := model.HotelFilter{
		City:    strings.TrimSpace(c.Query("city")),
		Country: strings.TrimSpace(c.Query("country")),
		Query:   strings.TrimSpace(c.Query("q")),
		Source:  strings.TrimSpace(c.Query("source")),
		Sort:    strings.ToLower(strings.TrimSpace(c.Query("sort"))),
	}
	if v := c.Query("min_stars"); v != "" {
		f.MinStars, _ = strconv.Atoi(v)
	}
	if v := c.Query("min_rating"); v != "" {
		f.MinRating, _ = strconv.ParseFloat(v, 64)
	}
	if v := c.Query("max_price"); v != "" {
		f.MaxPrice, _ = strconv.ParseFloat(v, 64)
	}
	return f
}

func (h *TravelHandler) listHotels(c *gin.Context) {
	var p model.Pagination
	if err := c.ShouldBindQuery(&p); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	hotels, total, err := h.svc.SearchHotels(c.Request.Context(), parseHotelFilter(c), &p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    hotels,
		Meta:    paginationResponse{Page: p.Page, PageSize: p.PageSize, Total: total, TotalPages: (total + p.PageSize - 1) / p.PageSize},
	})
}

func (h *TravelHandler) searchHotels(c *gin.Context) {
	h.listHotels(c)
}

func (h *TravelHandler) getHotel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	hotel, err := h.svc.GetHotel(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.Response{Success: false, Error: "hotel not found"})
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: hotel})
}

func (h *TravelHandler) hotelsByCity(c *gin.Context) {
	limit := 20
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}
	hotels, err := h.svc.HotelsByCity(c.Request.Context(), c.Param("city"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    hotels,
		Meta:    gin.H{"city": c.Param("city"), "count": len(hotels)},
	})
}

func (h *TravelHandler) listIntegrations(c *gin.Context) {
	if h.syncSvc == nil {
		c.JSON(http.StatusNotImplemented, model.Response{Success: false, Error: "sync not configured"})
		return
	}
	metas := h.syncSvc.Integrations()
	items := make([]model.IntegrationInfo, 0, len(metas))
	for _, m := range metas {
		items = append(items, model.IntegrationInfo{
			Name:             m.Name,
			Protocol:         m.Protocol,
			URL:              m.URL,
			Enabled:          m.Enabled,
			APIKeyConfigured: m.APIKeyConfigured,
			Capabilities:     m.Capabilities,
		})
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: items, Meta: gin.H{"count": len(items)}})
}

func (h *TravelHandler) testIntegration(c *gin.Context) {
	if h.syncSvc == nil {
		c.JSON(http.StatusNotImplemented, model.Response{Success: false, Error: "sync not configured"})
		return
	}
	name := c.Param("name")
	status, err := h.syncSvc.TestSource(c.Request.Context(), name)
	if err != nil {
		code := http.StatusBadGateway
		msg := err.Error()
		switch {
		case strings.Contains(msg, "not found"):
			code = http.StatusNotFound
		case strings.Contains(msg, "disabled"):
			code = http.StatusConflict
		}
		c.JSON(code, model.Response{Success: false, Error: msg})
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: gin.H{"name": name, "status": status}})
}

func (h *TravelHandler) syncSource(c *gin.Context) {
	if h.syncSvc == nil {
		c.JSON(http.StatusNotImplemented, model.Response{Success: false, Error: "sync not configured"})
		return
	}
	name := c.Param("name")
	res, err := h.syncSvc.SyncSource(c.Request.Context(), name)
	if errors.Is(err, service.ErrSyncInProgress) {
		c.JSON(http.StatusConflict, model.Response{Success: false, Error: err.Error()})
		return
	}
	if err != nil {
		code := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			code = http.StatusNotFound
		}
		c.JSON(code, model.Response{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: res})
}
