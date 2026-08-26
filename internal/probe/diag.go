package probe

type Diag struct {
	Failures     []string `json:"failures"`
	Blocked      int      `json:"blocked_confirms"`
	CircuitProbe string   `json:"circuit_probe"`
}

func (s *Sim) Diag() Diag {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Diag{
		Failures:     make([]string, 0, len(s.failures)),
		CircuitProbe: "simulated",
	}
	for id, fail := range s.failures {
		if fail {
			out.Failures = append(out.Failures, id)
		}
	}
	out.Blocked = len(s.confirms)
	return out
}
