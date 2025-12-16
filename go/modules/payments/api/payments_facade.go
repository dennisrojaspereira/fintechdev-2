package api

import (
	"encoding/json"
	"fintech-go/modules/payments/application"
	"fintech-go/modules/payments/domain"
	"net/http"
	"strconv"
	"strings"
)

type PaymentsFacade struct {
	createUC    *application.CreatePixPaymentUseCase
	authorizeUC *application.AuthorizePixUseCase
	settleUC    *application.SettlePixUseCase
	repo        domain.PixPaymentRepository
}

type createPixRequest struct {
	Amount float64 `json:"amount"`
}

func NewPaymentsFacade(createUC *application.CreatePixPaymentUseCase, authorizeUC *application.AuthorizePixUseCase, settleUC *application.SettlePixUseCase, repo domain.PixPaymentRepository) *PaymentsFacade {
	return &PaymentsFacade{createUC: createUC, authorizeUC: authorizeUC, settleUC: settleUC, repo: repo}
}

func (f *PaymentsFacade) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/payments/health", f.health)
	mux.HandleFunc("/payments/pix", f.create)
	mux.HandleFunc("/payments/pix/", f.routeWithID)
}

func (f *PaymentsFacade) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (f *PaymentsFacade) create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req createPixRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	payment, err := f.createUC.Execute(req.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, payment)
}

func (f *PaymentsFacade) routeWithID(w http.ResponseWriter, r *http.Request) {
	// expected /payments/pix/{id}/authorize or /settle or GET
	parts := splitPath(r.URL.Path)
	if len(parts) < 3 {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if len(parts) == 3 && r.Method == http.MethodGet {
		f.getByID(w, id)
		return
	}
	if len(parts) == 4 && r.Method == http.MethodPost {
		switch parts[3] {
		case "authorize":
			f.authorize(w, id)
			return
		case "settle":
			f.settle(w, id)
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *PaymentsFacade) authorize(w http.ResponseWriter, id int64) {
	payment, err := f.authorizeUC.Execute(id)
	if err != nil {
		http.Error(w, err.Error(), statusFromError(err))
		return
	}
	writeJSON(w, http.StatusOK, payment)
}

func (f *PaymentsFacade) settle(w http.ResponseWriter, id int64) {
	payment, err := f.settleUC.Execute(id)
	if err != nil {
		http.Error(w, err.Error(), statusFromError(err))
		return
	}
	writeJSON(w, http.StatusOK, payment)
}

func (f *PaymentsFacade) getByID(w http.ResponseWriter, id int64) {
	payment, err := f.repo.FindByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if payment == nil {
		http.Error(w, "payment not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, payment)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func splitPath(path string) []string {
	parts := strings.Split(path, "/")
	res := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			res = append(res, part)
		}
	}
	return res
}

func statusFromError(err error) int {
	if err != nil && err.Error() == "payment not found" {
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}
