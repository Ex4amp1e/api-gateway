package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Ex4amp1e/api-gateway/internal/model"
	"github.com/Ex4amp1e/api-gateway/pkg/mock"
	"github.com/go-chi/chi/v5"
)

const sla = 200 * time.Millisecond

type result[T any] struct {
	val T
	err error
}

func ChatSummaryHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), sla)
	defer cancel()

	chatId := chi.URLParam(r, "chatId")
	if chatId == "" {
		http.Error(w, "missing chatId URL parameter", http.StatusBadRequest)
		return
	}

	userCh := make(chan result[model.User], 1)
	permCh := make(chan result[model.Permissions], 1)
	vecCh := make(chan result[model.VectorContext], 1)

	go func() {
		u, err := mock.GetUser(ctx, chatId)
		userCh <- result[model.User]{val: u, err: err}
	}()

	go func() {
		p, err := mock.CheckAccess(ctx, "user", chatId)
		permCh <- result[model.Permissions]{val: p, err: err}
	}()

	go func() {
		v, err := mock.GetContext(ctx, "user", chatId)
		vecCh <- result[model.VectorContext]{val: v, err: err}
	}()

	var (
		userRes result[model.User]
		permRes result[model.Permissions]
		vecRes  result[model.VectorContext]
		gotUser bool
		gotPerm bool
	)

	for !gotUser || !gotPerm {
		select {
		case userRes = <-userCh:
			gotUser = true
			if userRes.err != nil {
				cancel()
				err := fmt.Errorf("UserService failed: %w", userRes.err)
				log.Printf("chatId=%s err=%v", chatId, err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case permRes = <-permCh:
			gotPerm = true
			if permRes.err != nil {
				cancel()
				err := fmt.Errorf("PermissionsService failed: %w", permRes.err)
				log.Printf("chatId=%s err=%v", chatId, err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case <-ctx.Done():
			log.Printf("SLA timeout chatId=%s err=%v", chatId, ctx.Err())
			http.Error(w, "upstream timeout", http.StatusInternalServerError)
			return
		}
	}

	var vector *model.VectorContext
	select {
	case vecRes = <-vecCh:
		if vecRes.err == nil {
			vector = &vecRes.val
		}
	default:
		select {
		case vecRes = <-vecCh:
			if vecRes.err == nil {
				vector = &vecRes.val
			} else {
				err := fmt.Errorf("VectorMemory service failed: %w", vecRes.err)
				log.Printf("chatId=%s err=%v", chatId, err)
			}
		case <-ctx.Done():
			log.Printf(
				"vector skipped due to SLA chatId=%s",
				chatId,
			)
		}
	}

	resp := model.ChatSummaryResponse{
		User:        userRes.val,
		Permissions: permRes.val,
		Vector:      vector,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
