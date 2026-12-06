package telegram

import (
	"strconv"
	"sync"

	"github.com/brom/pibot/internal/contract"
)

// deliveryHandles mints the identity the bridge records for one message it delivered.
//
// Row 14.6 decided the rule (2026-11-04, dialog token 7, option 1: the transport is known only to the
// concrete interface side). Row 14.8 builds the half that decision left unbuilt: the ledger used to hold the
// number the delivery method returned, so that number travelled into agent.ResumeRequest.LastDelivery and
// every side that stored it could recognise it as a transport message identity. A handle says nothing to a
// reader outside this package, and only the bridge can say which transport message it stands for.
//
// The shape is the one row 12.2 set for directory keys (internal/ui/telegram/dir_keys.go): a short key the
// bridge mints, a map that lives only in the bridge, and a counter that makes each handle distinct.
//
// The map is per process. After a restart the bridge holds handles it cannot resolve, and that is the
// honest state: the stored handle still identifies the delivery it names, and row 14.6 already made the
// notice say only that a delivery was recorded, never its value.
type deliveryHandles struct {
	mu       sync.Mutex
	byHandle map[contract.DeliveryRef]string
	next     int
}

// Mint records the transport message identity behind a fresh handle and returns the handle. A delivery
// method that answered without an identity still gets one: the bridge knows it delivered, and the ledger
// must be able to say so.
func (h *deliveryHandles) Mint(transportID string) contract.DeliveryRef {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.byHandle == nil {
		h.byHandle = make(map[contract.DeliveryRef]string)
	}
	h.next++
	ref := contract.DeliveryRef("d" + strconv.Itoa(h.next))
	h.byHandle[ref] = transportID
	return ref
}

// TransportID answers what a handle stands for, for the side that minted it. It reports false for a handle
// this process never issued, which is the state after a restart.
func (h *deliveryHandles) TransportID(ref contract.DeliveryRef) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id, ok := h.byHandle[ref]
	return id, ok
}
