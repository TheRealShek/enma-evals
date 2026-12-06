package batch

import (
	"fmt"
	"time"

	"evaltask/dispatcher"
	"evaltask/domain"
)

// Row represents one imported delivery schedule entry.
type Row struct {
	OrderID     string
	Address     string
	Express     bool
	WindowStart *time.Time
	WindowEnd   *time.Time
}

// Importer submits batches of delivery rows into the dispatcher.
type Importer struct {
	dispatch *dispatcher.Service
}

// NewImporter constructs a batch Importer.
func NewImporter(dispatch *dispatcher.Service) *Importer {
	return &Importer{dispatch: dispatch}
}

// ImportRows validates and dispatches every row in order.
func (i *Importer) ImportRows(rows []Row) ([]dispatcher.DispatchRecord, error) {
	records := make([]dispatcher.DispatchRecord, 0, len(rows))

	for idx, row := range rows {
		prio := domain.PriorityStandard
		if row.Express {
			prio = domain.PriorityExpress
		}

		rec, err := i.dispatch.Dispatch(dispatcher.DispatchRequest{
			OrderID:     row.OrderID,
			Destination: row.Address,
			Priority:    prio,
			WindowStart: row.WindowStart,
			WindowEnd:   row.WindowEnd,
		})
		if err != nil {
			return nil, fmt.Errorf("row %d (%s): %w", idx, row.OrderID, err)
		}

		records = append(records, rec)
	}

	return records, nil
}
