package http

import (
	"context"
	"net/http"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
)

// GradeMasteryQueries is getMySchoolGradeMastery (query.SchoolGradeMastery, F068 T040).
type GradeMasteryQueries interface {
	Mine(ctx context.Context) (dto.SchoolGradeMasteryView, error)
}

func init() {
	Operations["getMySchoolGradeMastery"] = player("getMySchoolGradeMastery", http.MethodGet, "/learning/mastery/school-grade",
		httpx.IdempotencyNone, 200)
}

var gradeMasteryRoutes = map[string]func(Handlers, http.ResponseWriter, *http.Request){
	"getMySchoolGradeMastery": Handlers.getMySchoolGradeMastery,
}

func (h Handlers) getMySchoolGradeMastery(w http.ResponseWriter, r *http.Request) {
	v, err := h.GradeMastery.Mine(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
