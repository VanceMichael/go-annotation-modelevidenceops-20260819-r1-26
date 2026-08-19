package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"modelevidenceops/internal/application"
	"modelevidenceops/internal/fault"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	service *application.Service
	logger  *slog.Logger
	mux     *http.ServeMux
}

func New(service *application.Service, logger *slog.Logger) *Server {
	s := &Server{service: service, logger: logger, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /readyz", s.ready)
	s.mux.HandleFunc("POST /api/artifacts/receive", s.receive)
	s.mux.HandleFunc("POST /api/findings/{id}/reviews", s.review)
}
func (s *Server) Handler() http.Handler { return s.requestID(s.recover(s.mux)) }
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "time": time.Now().UTC()})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.service.DB.Ping(r.Context()); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func (s *Server) receive(w http.ResponseWriter, r *http.Request) {
	var input application.ReceiveArtifactInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, r, fault.Wrap(fault.CodeInvalid, "http.receive", "invalid JSON", err))
		return
	}
	if input.TenantID == "" {
		input.TenantID = tenant(r)
	}
	result, err := s.service.ReceiveArtifact(r.Context(), input)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, result)
}
func (s *Server) review(w http.ResponseWriter, r *http.Request) {
	var input application.ApproveFindingInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, r, err)
		return
	}
	input.FindingID = r.PathValue("id")
	if input.TenantID == "" {
		input.TenantID = tenant(r)
	}
	approved, err := s.service.ApproveFinding(r.Context(), input)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"quorum_met": approved})
}
func tenant(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-Tenant-ID")); v != "" {
		return v
	}
	return "demo"
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

type key string

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = fmt.Sprintf("req-%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key("request-id"), id)))
	})
}
func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.logger.Error("panic recovered", "value", v)
				writeError(w, r, fault.New(fault.CodeInternal, "http.recover", "internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := 500
	switch fault.CodeOf(err) {
	case fault.CodeInvalid:
		status = 400
	case fault.CodeNotFound:
		status = 404
	case fault.CodeConflict, fault.CodePrecondition:
		status = 409
	case fault.CodeCanceled:
		status = 499
	}
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": string(fault.CodeOf(err)), "message": err.Error()}})
}
