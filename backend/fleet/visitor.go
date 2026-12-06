package fleet

import (
	"context"
	"time"

	"github.com/AyushM7/fleetops/backend/auth"
	"github.com/AyushM7/fleetops/backend/db"
	"github.com/AyushM7/fleetops/backend/proposal"
	"github.com/AyushM7/fleetops/backend/sim"
)

// NewVisitor owns a fresh simulator with a fixed preset and the supplied private
// database pool. Approval still requires independently authenticated operators.
func NewVisitor(id string, pool *db.Pool) (*Service, error) {
	if pool == nil {
		return nil, ErrConfig
	}
	simulator, width, height, err := sim.NewVisitorPreset(id)
	if err != nil {
		return nil, err
	}
	s, err := newService(simulator, simulator.Tick, pool, time.Now, func(ctx context.Context, id proposal.OperatorIdentity) bool {
		p, ok := auth.FromContext(ctx)
		return ok && p.Role == auth.Operator && p.Subject == id.Subject
	})
	if err != nil {
		return nil, err
	}
	s.layout = layoutFromSimulator(simulator, width, height)
	return s, nil
}

// RuntimeID is read-only provenance and never an authorization capability.
func (s *Service) RuntimeID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runtimeID
}
