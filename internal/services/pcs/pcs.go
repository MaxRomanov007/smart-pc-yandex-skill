package pcs

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MaxRomanov007/smart-pc-go-lib/api/response"
	"github.com/MaxRomanov007/smart-pc-go-lib/domain/models"
)

type Service struct {
	client *http.Client
	base   string
}

func New(base string) *Service {
	return &Service{
		client: &http.Client{},
		base:   base,
	}
}

func (s *Service) url(path string) string {
	return s.base + path
}

func (s *Service) userURL(uid, path string) string {
	return s.url(fmt.Sprintf("/u/%s%s", uid, path))
}

func (s *Service) GetPcs(r *http.Request, uid string) ([]models.Pc, error) {
	const op = "services.pcs.GetPcs"

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.userURL(uid, "/pcs"), nil)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create request: %w", op, err)
	}

	req.Header.Set("X-Userinfo", r.Header.Get("X-Userinfo"))

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to send request: %w", op, err)
	}
	defer resp.Body.Close()

	result := new(response.Response[[]models.Pc])
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, fmt.Errorf("%s: failed to decode response: %w", op, err)
	}

	if result.Status != response.StatusOK {
		return nil, fmt.Errorf("%s: response status is not OK: %s", op, result.Status)
	}

	return *result.Data, nil
}
