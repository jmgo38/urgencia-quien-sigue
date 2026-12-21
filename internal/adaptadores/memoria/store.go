package memoria

import (
	"context"
	"sync"
	"time"

	"github.com/jmgo38/urgencia-quien-sigue/internal/domain"
)

// Store EventStore + Alerts + AuditLog en memoria (demo / tests).
type Store struct {
	mu        sync.RWMutex
	seen      map[string]struct{}
	pacientes map[string]*domain.Paciente
	alertas   []domain.Alerta
	cambios   []domain.CambioEstado
}

func NewStore() *Store {
	return &Store{
		seen:      make(map[string]struct{}),
		pacientes: make(map[string]*domain.Paciente),
	}
}

func (s *Store) Seen(_ context.Context, eventID string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.seen[eventID]
	return ok, nil
}

func (s *Store) MarkSeen(_ context.Context, eventID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen[eventID] = struct{}{}
	return nil
}

func (s *Store) ClaimEvent(_ context.Context, eventID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.seen[eventID]; ok {
		return false, nil
	}
	s.seen[eventID] = struct{}{}
	return true, nil
}

func (s *Store) UnclaimEvent(_ context.Context, eventID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.seen, eventID)
	return nil
}

func (s *Store) GetPaciente(_ context.Context, pacienteID string) (*domain.Paciente, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pacientes[pacienteID]
	if !ok {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (s *Store) SavePaciente(_ context.Context, p *domain.Paciente) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *p
	s.pacientes[p.ID] = &cp
	return nil
}

func (s *Store) ListEnCola(_ context.Context) ([]domain.Paciente, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Paciente, 0)
	for _, p := range s.pacientes {
		if p.Estado.EnCola() {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (s *Store) ListPacientes(_ context.Context) ([]domain.Paciente, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Paciente, 0, len(s.pacientes))
	for _, p := range s.pacientes {
		out = append(out, *p)
	}
	return out, nil
}

func (s *Store) Emit(_ context.Context, a domain.Alerta) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.Timestamp.IsZero() {
		a.Timestamp = time.Now().UTC()
	}
	s.alertas = append(s.alertas, a)
	return nil
}

func (s *Store) List(_ context.Context) ([]domain.Alerta, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Alerta, len(s.alertas))
	copy(out, s.alertas)
	return out, nil
}

func (s *Store) AppendCambio(_ context.Context, c domain.CambioEstado) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cambios = append(s.cambios, c)
	return nil
}

func (s *Store) ListCambios(_ context.Context, pacienteID string) ([]domain.CambioEstado, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.CambioEstado, 0)
	for _, c := range s.cambios {
		if pacienteID == "" || c.PacienteID == pacienteID {
			out = append(out, c)
		}
	}
	return out, nil
}
