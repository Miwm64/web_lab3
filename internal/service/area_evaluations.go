package service

import "context"

type Coordinates struct {
	X *float64 `json:"x"`
	Y *float64 `json:"y"`
}

type AreaEvaluationRequest struct {
	VersionIDs []int64       `json:"versionIds"`
	R          *float64      `json:"r"`
	Points     []Coordinates `json:"points"`
}

type AreaEvaluation struct {
	Version Area   `json:"version"`
	Hits    []bool `json:"hits"`
}

func (s *Areas) Evaluate(ctx context.Context, req AreaEvaluationRequest) ([]AreaEvaluation, error) {
	ids := req.VersionIDs
	if len(ids) != 2 || ids[0] <= 0 || ids[1] <= 0 || ids[0] == ids[1] ||
		!validRadius(req.R) || len(req.Points) == 0 || len(req.Points) > maxBatchSize {
		return nil, ErrInvalidParams
	}

	for _, point := range req.Points {
		if !validCoordinates(point.X, point.Y) {
			return nil, ErrInvalidParams
		}
	}

	evaluations := make([]AreaEvaluation, len(ids))
	for i, id := range ids {
		area, err := s.Version(ctx, id)
		if err != nil {
			return nil, err
		}

		hits := make([]bool, len(req.Points))
		for j, point := range req.Points {
			hits[j] = area.Contains(*point.X, *point.Y, *req.R)
		}

		evaluations[i] = AreaEvaluation{Version: *area, Hits: hits}
	}

	return evaluations, nil
}
