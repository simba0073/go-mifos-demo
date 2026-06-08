package service

import (
	fineract "go-mifos-demo/internal/infratructure/fineract"
	dto "go-mifos-demo/internal/portfolio/savings/dto"
)

type Service struct {
	client *fineract.Client
}

func NewService() *Service {

	return &Service{
		client: fineract.NewFineractClient(),
	}
}

func (s *Service) CreateSavings(
	req dto.CreateSavingsRequest,
) ([]byte, error) {

	// payload, err := json.Marshal(req)
	// if err != nil {
	// 	return nil, err
	// }

	return s.client.Post("/savingsaccounts", req)
}

func (s *Service) GetAllSavings() ([]byte, error) {

	return s.client.Get("/savingsaccounts")
}

func (s *Service) GetSavingsByID(
	id string,
) ([]byte, error) {

	return s.client.Get("/savingsaccounts/" + id)
}
