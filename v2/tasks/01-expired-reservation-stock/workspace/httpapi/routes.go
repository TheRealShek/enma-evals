package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"evaltask/service"
)

const defaultReservationTTL = 15 * time.Minute

// Handler exposes HTTP endpoints backed by InventoryService.
type Handler struct {
	svc *service.InventoryService
	mux *http.ServeMux
}

// NewHandler wires all inventory and reservation HTTP routes.
func NewHandler(svc *service.InventoryService) *Handler {
	h := &Handler{
		svc: svc,
		mux: http.NewServeMux(),
	}

	h.registerRoutes()
	return h
}

// ServeHTTP dispatches HTTP requests to the configured router.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("/health", h.handleHealth)
	h.mux.HandleFunc("/items", h.handleItems)
	h.mux.HandleFunc("/items/", h.handleItemSubroutes)
	h.mux.HandleFunc("/low-stock", h.handleLowStock)
	h.mux.HandleFunc("/reservations", h.handleReservations)
	h.mux.HandleFunc("/reservations/", h.handleReservationSubroutes)
	h.mux.HandleFunc("/orders/", h.handleOrderSubroutes)
	h.mux.HandleFunc("/audit", h.handleAudit)
	h.mux.HandleFunc("/summary", h.handleSummary)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Service: "inventory-api",
	})
}

func (h *Handler) handleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.handleListItems(w, r)
	case http.MethodPost:
		h.handleCreateItem(w, r)
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
	}
}

func (h *Handler) handleListItems(w http.ResponseWriter, r *http.Request) {
	prefix := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("prefix")))

	offset, err := parsePaginationOffset(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "offset must be a non-negative integer")
		return
	}

	limit, err := parsePaginationLimit(r, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "limit must be a positive integer")
		return
	}

	items := h.svc.ListItems()
	filtered := items[:0]
	for _, item := range items {
		if prefix != "" && !strings.HasPrefix(item.SKU, prefix) {
			continue
		}
		filtered = append(filtered, item)
	}

	paged := applyWindowSlice(filtered, offset, limit)

	writeJSON(w, http.StatusOK, itemsResponse{
		Items: paged,
		Count: len(paged),
	})
}

func (h *Handler) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var req createItemRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	item, err := h.svc.RegisterItem(req.SKU, req.Name, req.OnHand, req.ReorderThreshold)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleItemSubroutes(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/items/")
	parts := splitNonEmptyPath(trimmed)

	switch len(parts) {
	case 1:
		h.handleSingleItem(w, r, parts[0])
	case 2:
		switch parts[1] {
		case "restock":
			h.handleRestockItem(w, r, parts[0])
		case "availability":
			h.handleGetAvailability(w, r, parts[0])
		default:
			writeError(w, http.StatusNotFound, "unknown item endpoint")
		}
	default:
		writeError(w, http.StatusNotFound, "unknown item path")
	}
}

func (h *Handler) handleSingleItem(w http.ResponseWriter, r *http.Request, sku string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	item, err := h.svc.GetItem(sku)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleRestockItem(w http.ResponseWriter, r *http.Request, sku string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}

	var req restockRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid restock body: "+err.Error())
		return
	}

	item, err := h.svc.Restock(sku, req.Delta)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleLowStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	items, err := h.svc.ListLowStock()
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, lowStockResponse{
		Items: items,
		Count: len(items),
	})
}

func (h *Handler) handleReservations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}

	var req createReservationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid reservation body: "+err.Error())
		return
	}

	ttl := defaultReservationTTL
	if req.TTLSeconds > 0 {
		ttl = time.Duration(req.TTLSeconds) * time.Second
	} else if req.TTLSeconds < 0 {
		writeError(w, http.StatusBadRequest, "ttl_seconds cannot be negative")
		return
	}

	res, err := h.svc.CreateReservation(req.SKU, req.OrderID, req.Quantity, ttl)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleReservationSubroutes(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/reservations/")
	parts := splitNonEmptyPath(trimmed)

	switch len(parts) {
	case 1:
		h.handleGetReservation(w, r, parts[0])
	case 2:
		switch parts[1] {
		case "confirm":
			h.handleConfirmReservation(w, r, parts[0])
		case "release":
			h.handleReleaseReservation(w, r, parts[0])
		default:
			writeError(w, http.StatusNotFound, "unknown reservation action")
		}
	default:
		writeError(w, http.StatusNotFound, "unknown reservation path")
	}
}

func (h *Handler) handleGetReservation(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	res, err := h.svc.GetReservation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleConfirmReservation(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}

	res, err := h.svc.ConfirmReservation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleReleaseReservation(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}

	res, err := h.svc.ReleaseReservation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleOrderSubroutes(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/orders/")
	parts := splitNonEmptyPath(trimmed)

	if len(parts) != 2 {
		writeError(w, http.StatusNotFound, "unknown order endpoint")
		return
	}

	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	switch parts[1] {
	case "reservations":
		list, err := h.svc.ListOrderReservations(parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, reservationsResponse{
			Reservations: list,
			Count:        len(list),
		})
	case "summary":
		h.handleOrderSummary(w, parts[0])
	default:
		writeError(w, http.StatusNotFound, "unknown order endpoint")
	}
}

func (h *Handler) handleOrderSummary(w http.ResponseWriter, orderID string) {
	list, err := h.svc.ListOrderReservations(orderID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	totalUnits := 0
	confirmed := 0
	for _, res := range list {
		totalUnits += res.Quantity
		if res.Status == "confirmed" {
			confirmed += res.Quantity
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"order_id":        orderID,
		"reservations":    len(list),
		"total_units":     totalUnits,
		"confirmed_units": confirmed,
	})
}

func (h *Handler) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	skuFilter := normalizeQuerySKU(r)
	actionFilter := strings.TrimSpace(r.URL.Query().Get("action"))

	offset, err := parsePaginationOffset(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "offset must be a non-negative integer")
		return
	}

	limit, err := parsePaginationLimit(r, 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "limit must be a positive integer")
		return
	}

	entries := h.svc.ListAudit()
	filtered := entries[:0]
	for _, entry := range entries {
		if skuFilter != "" && entry.SKU != skuFilter {
			continue
		}
		if actionFilter != "" && entry.Action != actionFilter {
			continue
		}
		filtered = append(filtered, entry)
	}

	paged := applyWindowSlice(filtered, offset, limit)

	writeJSON(w, http.StatusOK, auditResponse{
		Entries: paged,
		Count:   len(paged),
	})
}

func splitNonEmptyPath(raw string) []string {
	if raw == "" {
		return nil
	}

	segments := strings.Split(raw, "/")
	out := make([]string, 0, len(segments))
	for _, seg := range segments {
		if seg != "" {
			out = append(out, seg)
		}
	}

	return out
}

func writeMethodNotAllowed(w http.ResponseWriter, allowed ...string) {
	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
	}

	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// parseOptionalBool parses a query parameter when supplied, returning defaultVal if empty.
func parseOptionalBool(raw string, defaultVal bool) (bool, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return defaultVal, nil
	}

	return strconv.ParseBool(trimmed)
}

// sanitizeSummaryFlag normalizes optional summary mode query flags.
func sanitizeSummaryFlag(r *http.Request) (bool, error) {
	return parseOptionalBool(r.URL.Query().Get("include_zero"), true)
}

// buildAvailabilityHeaders applies cache control headers for stock snapshots.
func buildAvailabilityHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Inventory-View", "realtime")
}

// normalizeQuerySKU reads and cleans an optional sku query parameter.
func normalizeQuerySKU(r *http.Request) string {
	return strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("sku")))
}

// parsePaginationOffset validates optional non-negative offset query values.
func parsePaginationOffset(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("offset"))
	if raw == "" {
		return 0, nil
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if val < 0 {
		return 0, errors.New("offset must be non-negative")
	}

	return val, nil
}

// parsePaginationLimit validates optional positive limit query values with fallback.
func parsePaginationLimit(r *http.Request, fallback int) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return fallback, nil
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if val <= 0 {
		return 0, errors.New("limit must be positive")
	}

	return val, nil
}

// applyWindowSlice slices a generic list using offset and limit bounds.
func applyWindowSlice[T any](items []T, offset, limit int) []T {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return nil
	}

	remaining := len(items) - offset
	end := len(items)
	if limit > 0 && limit < remaining {
		end = offset + limit
	}

	return items[offset:end]
}

// verifyAcceptJSON checks whether the client accepts JSON or wildcard responses.
func verifyAcceptJSON(r *http.Request) bool {
	accept := strings.TrimSpace(r.Header.Get("Accept"))
	if accept == "" || accept == "*/*" {
		return true
	}

	return strings.Contains(accept, "application/json")
}

// handleSummary returns an aggregate catalog and low-stock snapshot.
func (h *Handler) handleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	includeZero, err := sanitizeSummaryFlag(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "include_zero must be a boolean")
		return
	}

	items := h.svc.ListItems()
	low, err := h.svc.ListLowStock()
	if err != nil {
		writeServiceError(w, err)
		return
	}

	countedItems := 0
	totalOnHand := 0
	for _, item := range items {
		if !includeZero && item.OnHand == 0 {
			continue
		}
		countedItems++
		totalOnHand += item.OnHand
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"item_count":    countedItems,
		"low_stock":     len(low),
		"total_on_hand": totalOnHand,
		"audit_entries": len(h.svc.ListAudit()),
	})
}

// handleGetAvailability serves current stock availability for a SKU.
func (h *Handler) handleGetAvailability(w http.ResponseWriter, r *http.Request, sku string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}

	if !verifyAcceptJSON(r) {
		writeError(w, http.StatusNotAcceptable, "only application/json is supported")
		return
	}

	avail, err := h.svc.Availability(sku)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	buildAvailabilityHeaders(w)
	writeJSON(w, http.StatusOK, avail)
}
