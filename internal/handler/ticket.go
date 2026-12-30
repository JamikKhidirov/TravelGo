package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-travel/internal/i18n"
	"go-travel/internal/model"
	"go-travel/internal/service"
)

type TicketHandler struct {
	ticketSvc  *service.TicketService
	travelSvc  *service.TravelService
	voucherSvc *service.VoucherService
}

func NewTicketHandler(ticketSvc *service.TicketService, travelSvc *service.TravelService, voucherSvc *service.VoucherService) *TicketHandler {
	return &TicketHandler{ticketSvc: ticketSvc, travelSvc: travelSvc, voucherSvc: voucherSvc}
}

func (h *TicketHandler) RegisterRoutes(r *gin.RouterGroup) {
	tickets := r.Group("/tickets")
	{
		tickets.GET("", h.list)
		tickets.GET("/search", h.search)
		tickets.GET("/russian", h.russian)
		tickets.GET("/:id", h.get)
	}
	r.GET("/cities/:city/packages", h.cityPackages)
	r.GET("/translate", h.translate)
	r.POST("/translate", h.translateBulk)
}

// parseTicketFilter reads the historical and the extended ticket query
// parameters. Historical parameters keep their exact meaning; new parameters
// (source, currency, country, origin_country, destination_country, carrier,
// class, q, sort, lang) are optional and ignored when empty.
func parseTicketFilter(c *gin.Context) (model.TicketFilter, string, error) {
	return parseTicketFilterWithFrom(c, true)
}

// parseTicketFilterWithFrom is the shared parser. Ticket listings treat
// `from` as an RFC3339 departure timestamp; the price calendar uses `from` as
// a YYYY-MM-DD range boundary, so it disables the RFC3339 parsing.
func parseTicketFilterWithFrom(c *gin.Context, parseFrom bool) (model.TicketFilter, string, error) {
	f := model.TicketFilter{
		Type:               c.Query("type"),
		Origin:             c.Query("origin"),
		Destination:        c.Query("destination"),
		Source:             c.Query("source"),
		Currency:           c.Query("currency"),
		Country:            c.Query("country"),
		OriginCountry:      c.Query("origin_country"),
		DestinationCountry: c.Query("destination_country"),
		Carrier:            c.Query("carrier"),
		Class:              c.Query("class"),
		Query:              c.Query("q"),
		Sort:               strings.ToLower(strings.TrimSpace(c.Query("sort"))),
	}
	if v := c.Query("from"); parseFrom && v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return f, "", errInvalidFrom
		}
		f.From = &t
	}
	switch f.Sort {
	case "", "price_asc", "price_desc", "departure_asc", "departure_desc", "duration_asc", "duration_desc":
	default:
		return f, "", errInvalidSort
	}
	langRaw := c.Query("lang")
	if langRaw != "" && i18n.NormalizeLang(langRaw) == "" {
		return f, "", errInvalidLang
	}
	return f, i18n.NormalizeLang(langRaw), nil
}

type queryError string

func (e queryError) Error() string { return string(e) }

const (
	errInvalidFrom = queryError("from must be RFC3339")
	errInvalidSort = queryError("sort must be one of price_asc, price_desc, departure_asc, departure_desc, duration_asc, duration_desc")
	errInvalidLang = queryError("lang must be ru or en")
)

func (h *TicketHandler) list(c *gin.Context) {
	var p model.Pagination
	_ = c.ShouldBindQuery(&p)
	filter, lang, err := parseTicketFilter(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	items, total, err := h.ticketSvc.ListFiltered(c.Request.Context(), filter, &p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{Success: false, Error: err.Error()})
		return
	}
	i18n.EnrichTickets(items, lang)
	c.JSON(http.StatusOK, model.Response{Success: true, Data: items, Meta: model.PaginationResponse{Page: p.Page, PageSize: p.PageSize, Total: total, TotalPages: pageCount(total, p.PageSize)}})
}

func (h *TicketHandler) search(c *gin.Context) {
	var p model.Pagination
	_ = c.ShouldBindQuery(&p)
	filter, lang, err := parseTicketFilter(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	items, total, err := h.ticketSvc.SearchFiltered(c.Request.Context(), filter, &p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{Success: false, Error: err.Error()})
		return
	}
	i18n.EnrichTickets(items, lang)
	c.JSON(http.StatusOK, model.Response{Success: true, Data: items, Meta: model.PaginationResponse{Page: p.Page, PageSize: p.PageSize, Total: total, TotalPages: pageCount(total, p.PageSize)}})
}

// russian returns tickets that depart from or arrive in Russia (stored either
// as "Россия" or "Russia"). It is a convenience wrapper over the same filter
// set as GET /tickets.
func (h *TicketHandler) russian(c *gin.Context) {
	var p model.Pagination
	_ = c.ShouldBindQuery(&p)
	filter, lang, err := parseTicketFilter(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	filter.RussianOnly = true
	items, total, err := h.ticketSvc.ListFiltered(c.Request.Context(), filter, &p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{Success: false, Error: err.Error()})
		return
	}
	i18n.EnrichTickets(items, lang)
	c.JSON(http.StatusOK, model.Response{Success: true, Data: items, Meta: model.PaginationResponse{Page: p.Page, PageSize: p.PageSize, Total: total, TotalPages: pageCount(total, p.PageSize)}})
}

func (h *TicketHandler) get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "invalid id"})
		return
	}
	langRaw := c.Query("lang")
	if langRaw != "" && i18n.NormalizeLang(langRaw) == "" {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: errInvalidLang.Error()})
		return
	}
	t, err := h.ticketSvc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.Response{Success: false, Error: err.Error()})
		return
	}
	i18n.EnrichTicket(t, i18n.NormalizeLang(langRaw))
	c.JSON(http.StatusOK, model.Response{Success: true, Data: t})
}

func (h *TicketHandler) cityPackages(c *gin.Context) {
	city := c.Param("city")
	p := &model.Pagination{Page: 1, PageSize: 20}
	dests, _, _ := h.travelSvc.SearchDestinations(c.Request.Context(), city, "", "", 0, 0, p)
	tours, _, _ := h.travelSvc.SearchTours(c.Request.Context(), city, nil, nil, 0, 0, 0, 0, p)
	vouchers, _ := h.voucherSvc.ByCity(c.Request.Context(), city, 20)
	tickets, _ := h.ticketSvc.ByCity(c.Request.Context(), city, 20)
	hotels, _ := h.travelSvc.HotelsByCity(c.Request.Context(), city, 20)
	i18n.EnrichTickets(tickets, i18n.NormalizeLang(c.Query("lang")))
	c.JSON(http.StatusOK, model.Response{Success: true, Data: gin.H{
		"city":         city,
		"destinations": dests,
		"tours":        tours,
		"vouchers":     vouchers,
		"tickets":      tickets,
		"hotels":       hotels,
	}})
}

// --- Translation endpoints ---------------------------------------------------

type translateResult struct {
	Text         string            `json:"text"`
	Translation  string            `json:"translation"`
	To           string            `json:"to"`
	Found        bool              `json:"found"`
	Kind         string            `json:"kind,omitempty"`
	Translations map[string]string `json:"translations"`
}

func validKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "", i18n.KindCity, i18n.KindCountry, i18n.KindCarrier, i18n.KindClass:
		return true
	default:
		return false
	}
}

func resolveTargetLang(raw string) (string, bool) {
	if strings.TrimSpace(raw) == "" {
		return i18n.LangEN, true
	}
	lang := i18n.NormalizeLang(raw)
	return lang, lang != ""
}

func translateOne(text, to, kind string) translateResult {
	kind = strings.ToLower(strings.TrimSpace(kind))
	translation, found := i18n.TranslateTo(text, to, kind)
	res := translateResult{
		Text:         text,
		Translation:  translation,
		To:           to,
		Found:        found,
		Translations: map[string]string{},
	}
	if kind != "" {
		res.Kind = kind
	} else if found {
		res.Kind = i18n.DetectKind(text)
	}
	for _, lang := range i18n.SupportedLanguages() {
		if v, ok := i18n.TranslateTo(text, lang, kind); ok {
			res.Translations[lang] = v
		}
	}
	return res
}

// translate is GET /api/v1/translate?text=Москва&to=en&kind=city.
func (h *TicketHandler) translate(c *gin.Context) {
	text := c.Query("text")
	if strings.TrimSpace(text) == "" {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "text is required"})
		return
	}
	toRaw := c.Query("to")
	if toRaw == "" {
		toRaw = c.Query("lang")
	}
	to, ok := resolveTargetLang(toRaw)
	if !ok {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "unsupported language, supported: ru, en"})
		return
	}
	kind := c.Query("kind")
	if !validKind(kind) {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "kind must be one of city, country, carrier, class"})
		return
	}
	res := translateOne(text, to, kind)
	c.JSON(http.StatusOK, model.Response{Success: true, Data: res})
}

type translateBulkRequest struct {
	Text  string   `json:"text"`
	Texts []string `json:"texts"`
	To    string   `json:"to"`
	Lang  string   `json:"lang"`
	Kind  string   `json:"kind"`
}

// translateBulk is POST /api/v1/translate with {"texts":[...],"to":"en"}.
func (h *TicketHandler) translateBulk(c *gin.Context) {
	var req translateBulkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: err.Error()})
		return
	}
	texts := req.Texts
	if req.Text != "" {
		texts = append([]string{req.Text}, texts...)
	}
	if len(texts) == 0 {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "texts is required"})
		return
	}
	if len(texts) > 200 {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "too many texts, maximum is 200"})
		return
	}
	toRaw := req.To
	if toRaw == "" {
		toRaw = req.Lang
	}
	to, ok := resolveTargetLang(toRaw)
	if !ok {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "unsupported language, supported: ru, en"})
		return
	}
	if !validKind(req.Kind) {
		c.JSON(http.StatusBadRequest, model.Response{Success: false, Error: "kind must be one of city, country, carrier, class"})
		return
	}
	items := make([]translateResult, 0, len(texts))
	for _, text := range texts {
		items = append(items, translateOne(text, to, req.Kind))
	}
	c.JSON(http.StatusOK, model.Response{Success: true, Data: gin.H{
		"to":    to,
		"count": len(items),
		"items": items,
	}})
}

func pageCount(total, size int) int {
	if size <= 0 {
		size = 20
	}
	if total == 0 {
		return 0
	}
	return (total + size - 1) / size
}
