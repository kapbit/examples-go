package http

import (
	"encoding/json"
	"net/http"

	tdto "github.com/kapbit/examples-go/saga/services/transfer/dto"
	"github.com/kapbit/kapbit-go"
	wfl "github.com/kapbit/kapbit-go/workflow"
)

// MakeServer creates an HTTP server for the transfer service.
func MakeServer(addr string, kbit *kapbit.Kapbit) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/transfer", func(w http.ResponseWriter, r *http.Request) {
		var input tdto.Input
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := kbit.ExecWorkflow(
			wfl.ID(input.TxnID),
			wfl.Type("transfer"),
			input,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}
