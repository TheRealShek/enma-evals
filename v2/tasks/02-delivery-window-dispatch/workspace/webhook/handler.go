package webhook

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"evaltask/dispatcher"
	"evaltask/domain"
)

type Payload struct {
	OrderID     string `json:"order_id"`
	Destination string `json:"destination"`
	Priority    string `json:"priority"`
	WindowStart string `json:"window_start,omitempty"`
	WindowEnd   string `json:"window_end,omitempty"`
}

// Adapter receives external delivery webhooks and forwards them to the dispatcher.
type Adapter struct {
	dispatch *dispatcher.Service
}

// NewAdapter constructs a webhook Adapter.
func NewAdapter(dispatch *dispatcher.Service) *Adapter {
	return &Adapter{dispatch: dispatch}
}

// HandleDelivery decodes a webhook JSON payload and dispatches the order.
func (a *Adapter) HandleDelivery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	defer r.Body.Close()

	var req Payload
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json payload")
		return
	}

	prio, err := domain.NormalizePriority(req.Priority)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	rec, err := a.dispatch.Dispatch(dispatcher.DispatchRequest{
		OrderID:     req.OrderID,
		Destination: req.Destination,
		Priority:    prio,
		WindowStart: req.WindowStart,
		WindowEnd:   req.WindowEnd,
	})
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, domain.ErrInvalidOrder) || errors.Is(err, domain.ErrInvalidWindow) {
			status = http.StatusBadRequest
		}
		writeJSONError(w, status, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(rec)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
