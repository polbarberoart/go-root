package home

import "time"

// SetNow fija el reloj del handler en los tests de caja negra (home_test).
func (h *Handler) SetNow(now func() time.Time) { h.now = now }
